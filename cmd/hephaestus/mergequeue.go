package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/runewake2/sisyphus/internal/hephaestus/mergeorder"
	"github.com/runewake2/sisyphus/internal/hephaestus/mergequeue"
	"github.com/runewake2/sisyphus/internal/hephaestus/mq"
	"github.com/runewake2/sisyphus/internal/hephaestus/repo"
	"github.com/runewake2/sisyphus/internal/hephaestus/sisyphus"
)

// runRequest is the data of a message that asks the merge queue for a run.
type runRequest struct {
	Tasks  []string `json:"tasks"`
	Onto   string   `json:"onto,omitempty"`
	Name   string   `json:"name,omitempty"`
	Checks string   `json:"checks,omitempty"`
	Batch  int      `json:"batch,omitempty"`
}

func mergeQueueCommand(w workspace, findRepo func() (repo.Repo, error)) *cobra.Command {
	var onto, name, checks, conflictsTo string
	var fromMessage, asJSON, queued bool
	var batch int
	cmd := &cobra.Command{
		Use:   "merge-queue [<task>...]",
		Short: "Make one linear history from the work of a set of tasks.",
		Long: "Make one linear history from the work of a set of tasks: sisyphus issues, each with the bookmark of " +
			"its work. In a scratch working copy on --onto (a jj workspace in a jj repo, a git worktree in a git " +
			"repo), it merges the commits of each bookmark in the order of " +
			"merge-order, renumbers decision records that collide, gives the unreleased changelog entries of each " +
			"bookmark their versions in a commit \"merge-queue: give versions to <bookmark>\", and runs --checks. A task " +
			"whose issue is open or in progress closes in that commit, with a note: the issue closes on the line " +
			"that has its work, when the line passes the checks. With " +
			"--batch, up to that many bookmarks go on the line before one run of --checks; a batch that fails " +
			"splits in two until the checks find each bookmark that fails. A " +
			"bookmark that conflicts, fails the checks, or comes after one that is left out is left out: its tasks " +
			"get a note, and a conflict a message to --conflicts-to, and its bookmark does not change. The result is " +
			"the bookmark --name (default merge-queue/<date>), and each merged bookmark is rebased onto it, so that " +
			"it is in the history of --onto when a human moves --onto to the line. It never moves --onto, and never " +
			"pushes. With --queued, the run also takes every task that waits in the queue of the repo (hephaestus queue); " +
			"each task that the run merges or leaves out leaves the queue, and the others wait again. With --from-message, the set of tasks " +
			"comes from the data of the message on standard input, as a tool agent gives it: " +
			`{"tasks": [...], "onto": ..., "name": ..., "checks": ..., "batch": ...}.\n\n` +
			"Exit codes: 0 when the work of every bookmark is in the line, or was in --onto already; 2 when the run " +
			"left a bookmark out, for a conflict, the checks, or another reason in the report (the line of the other " +
			"bookmarks is still made); 1 when the run could not happen. As a tool agent, exit code 2 stops the task " +
			"for a human, with the report in its Notes.",
		RunE: func(cmd *cobra.Command, args []string) error {
			var result *mergequeue.Report   // the report of the run, when it happened
			var fromQueue []mergeorder.Task // queued tasks that the tracker does not have
			request := runRequest{Tasks: args, Onto: onto, Name: name, Checks: checks, Batch: batch}
			if fromMessage {
				if len(args) > 0 {
					return errors.New("Give the tasks as arguments or in a message (--from-message), not both.")
				}
				var m mq.Message
				if err := json.NewDecoder(cmd.InOrStdin()).Decode(&m); err != nil {
					return fmt.Errorf("Standard input is not a message: %v.", err)
				}
				var data runRequest
				if len(m.Data) > 0 && json.Unmarshal(m.Data, &data) != nil {
					return errors.New(`The data of the message is not an object: give the tasks in it, for example {"tasks": ["fix-login-bug"]}.`)
				}
				if len(data.Tasks) == 0 && !queued {
					return errors.New(`The message has no tasks: give them in its data, for example {"tasks": ["fix-login-bug"]}.`)
				}
				request.Tasks = data.Tasks
				if data.Onto != "" {
					request.Onto = data.Onto
				}
				if data.Name != "" {
					request.Name = data.Name
				}
				if data.Checks != "" {
					request.Checks = data.Checks
				}
				if data.Batch != 0 {
					request.Batch = data.Batch
				}
			}
			if request.Batch < 1 {
				return fmt.Errorf("The batch must be 1 or more, not %d.", request.Batch)
			}
			if len(request.Tasks) == 0 && !queued {
				return errors.New("Give the tasks to merge, or take them from the queue with --queued.")
			}
			r, err := findRepo()
			if err != nil {
				return err
			}
			if request.Name == "" {
				if request.Name, err = freeName(r, "merge-queue/"+time.Now().Format("2006-01-02")); err != nil {
					return err
				}
			}
			if queued {
				q := mergequeue.OpenQueue(r.SharedDir())
				taken, err := q.Take(request.Name, time.Now())
				if err != nil {
					return err
				}
				// Each task of the queue that the run handles leaves the queue at the end. Without a
				// result, for example after an error, they wait again.
				var handled []string
				defer func() {
					if err := q.Finish(request.Name, handled); err != nil {
						fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not update the queue %s: %v\n", q.Path, err)
					}
				}()
				if len(request.Tasks) == 0 && len(taken) == 0 {
					fmt.Fprintln(cmd.OutOrStdout(), "The queue is empty: nothing to do.")
					return nil
				}
				var ready []string
				for _, e := range taken {
					ready = append(ready, e.Task)
					if _, err := sisyphus.Show(w.directory(), e.Task); err == nil {
						request.Tasks = append(request.Tasks, e.Task) // the tracker has it: read it fresh
					} else {
						// The issue is only on the bookmark of its work: merge from what the queue has.
						// An entry from before the queue kept the state is of a closed issue.
						state := e.IssueState
						if state == "" {
							state = "closed"
						}
						fromQueue = append(fromQueue, mergeorder.Task{Name: e.Task, State: state, Bookmark: e.Bookmark, DependsOn: e.DependsOn})
					}
				}
				defer func() {
					if result != nil {
						handled = ready
					}
				}()
			}
			tasks, err := resolveTasks(w.directory(), request.Tasks)
			if err != nil {
				return err
			}
			tasks = append(tasks, fromQueue...)
			report, err := mergequeue.Run(cmd.Context(), mergequeue.Options{
				Repo: r, Tasks: tasks, Base: request.Onto, Name: request.Name, Checks: request.Checks, Batch: request.Batch,
				Out: cmd.ErrOrStderr(), Now: time.Now,
			})
			if err != nil {
				return err
			}
			result = &report
			if report.Created {
				// The merge happened with jj; git users of a colocated repo see the new bookmark
				// only after an export. Best effort, as before: the line exists either way, and
				// the next jj command of a colocated repo exports it too.
				r.ExportBookmarks()
			}
			recordLeftOut(cmd, w, r, report, conflictsTo)
			announce(cmd, r, report)
			if asJSON {
				if err := writeJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			} else {
				printReport(cmd.OutOrStdout(), cmd.ErrOrStderr(), report)
			}
			return leftOutError(report)
		},
	}
	cmd.Flags().StringVar(&onto, "onto", "main", "The base of the new line. It does not change.")
	cmd.Flags().StringVar(&name, "name", "", "The bookmark of the result. Default: merge-queue/<date>, with -2, -3, ... when it exists.")
	cmd.Flags().StringVar(&checks, "checks", "", "A command line that must succeed after each bookmark, in the scratch working copy, for example the tests.")
	cmd.Flags().IntVar(&batch, "batch", 1, "How many bookmarks go on the line before one run of --checks. A batch that fails splits, until the checks find the bookmark that fails.")
	cmd.Flags().StringVar(&conflictsTo, "conflicts-to", "engineer", "The role that gets a message about each conflict, if the message queue runs.")
	cmd.Flags().BoolVar(&fromMessage, "from-message", false, "Read the set of tasks from the message on standard input, as a tool agent gives it.")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the report as JSON.")
	cmd.Flags().BoolVar(&queued, "queued", false, "Also merge every task that waits in the queue of the repo (hephaestus queue), in batches of --batch.")
	return cmd
}

// freeName returns prefix, or prefix-2, prefix-3, and so on: the first that is not a bookmark yet.
func freeName(r repo.Repo, prefix string) (string, error) {
	for i := 1; ; i++ {
		name := prefix
		if i > 1 {
			name = fmt.Sprintf("%s-%d", prefix, i)
		}
		if !r.HasBookmark(name) {
			return name, nil
		}
	}
}

// recordLeftOut adds a note to each task of a bookmark that the run left out, and sends a message
// about each conflict to the role conflictsTo. The tool agent that runs the merge queue sends the
// report to the sender of the request.
func recordLeftOut(cmd *cobra.Command, w workspace, r repo.Repo, report mergequeue.Report, conflictsTo string) {
	date := time.Now().Format("2006-01-02")
	client, queueErr := mq.Connect(r.SharedDir())
	for _, left := range report.LeftOut {
		if left.Reason == "nothing" {
			continue
		}
		detail := left.Detail
		if len(left.Files) > 0 {
			detail += ". Files: " + strings.Join(left.Files, ", ")
		}
		for _, task := range left.Tasks {
			note := fmt.Sprintf("%s: the merge queue left the work of this task (%s) out of %s: %s.", date, left.Bookmark, report.Name, strings.TrimSuffix(detail, "."))
			if _, err := sisyphus.Run(w.directory(), "edit", task, "notes", "--append", "--", note); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not record in %s why its work was left out: %v\n", task, err)
			}
		}
		if left.Reason != "conflict" || conflictsTo == "" {
			continue
		}
		if queueErr != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: the conflict of %s needs %s or a human, but no message was sent: %v\n", left.Bookmark, conflictsTo, queueErr)
			continue
		}
		data, _ := json.Marshal(left)
		body := fmt.Sprintf("The merge queue left %s out of %s: %s. It does not resolve a conflict that needs judgment.", left.Bookmark, report.Name, detail)
		if _, err := client.Send(mq.Message{From: "merge-queue", To: mq.Address{Role: conflictsTo}, Kind: "conflict", Issue: first(left.Tasks), Body: body, Data: data}); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not send the conflict of %s to %s: %v\n", left.Bookmark, conflictsTo, err)
		}
	}
}

// announce broadcasts merge-queue-done for a run that made a line, so that the roles that check a
// line before a human moves the base, for example the release manager, can start. With no message
// queue, it does nothing.
func announce(cmd *cobra.Command, r repo.Repo, report mergequeue.Report) {
	if !report.Created {
		return
	}
	client, err := mq.Connect(r.SharedDir())
	if err != nil {
		return
	}
	merged, leftOut := []string{}, []string{}
	for _, m := range report.Merged {
		merged = append(merged, m.Bookmark)
	}
	for _, l := range report.LeftOut {
		leftOut = append(leftOut, l.Bookmark)
	}
	data, _ := json.Marshal(map[string]any{"bookmark": report.Name, "base": report.Base, "head": report.Head, "merged": merged, "left-out": leftOut})
	body := fmt.Sprintf("The merge queue made %s on %s: %d bookmarks merged, %d left out. A human checks it before %s moves.", report.Name, report.Base, len(merged), len(leftOut), report.Base)
	if _, err := client.Send(mq.Message{ID: "merge-queue-done-" + report.Name, From: "merge-queue", To: mq.Address{Broadcast: true}, Kind: "merge-queue-done", Body: body, Data: data}); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not broadcast merge-queue-done for %s: %v\n", report.Name, err)
	}
}

// leftOutExit is the exit code of a run that left work out.
const leftOutExit = 2

// leftOutError returns an error with exit code 2 when the run left out a bookmark that has work. A
// bookmark whose work is in the base already is not left out.
func leftOutError(report mergequeue.Report) error {
	var left []string
	for _, l := range report.LeftOut {
		if l.Reason != "nothing" {
			left = append(left, fmt.Sprintf("%s (%s)", l.Bookmark, l.Reason))
		}
	}
	if len(left) == 0 {
		return nil
	}
	total := len(report.Merged) + len(left)
	return exitError{code: leftOutExit, message: fmt.Sprintf("The merge queue left %d of %d bookmarks out: %s.", len(left), total, strings.Join(left, ", "))}
}

func first(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[0]
}

func printReport(out, errOut io.Writer, report mergequeue.Report) {
	if report.Created {
		fmt.Fprintf(out, "%s at %.12s, on %s (%.12s):\n", report.Name, report.Head, report.Base, report.BaseID)
	} else {
		fmt.Fprintf(out, "Nothing merged: %s was not created. %s (%.12s) does not change.\n", report.Name, report.Base, report.BaseID)
	}
	for _, m := range report.Merged {
		fmt.Fprintf(out, "%d. %s (%s): %d %s\n", m.Place, m.Bookmark, strings.Join(m.Tasks, ", "), m.Commits, plural(m.Commits, "change", "changes"))
		for _, v := range m.Versions {
			fmt.Fprintf(out, "   %s -> %s\n", v.Entry, v.Version)
		}
		for _, rn := range m.Renumbered {
			fmt.Fprintf(out, "   %s -> %s\n", rn.From, rn.To)
		}
		for _, task := range m.Closed {
			fmt.Fprintf(out, "   %s: closed\n", task)
		}
	}
	for _, left := range report.LeftOut {
		fmt.Fprintf(out, "left out: %s (%s): %s: %s\n", left.Bookmark, strings.Join(left.Tasks, ", "), left.Reason, strings.ReplaceAll(left.Detail, "\n", "\n    "))
		if len(left.Files) > 0 {
			fmt.Fprintf(out, "    files: %s\n", strings.Join(left.Files, ", "))
		}
	}
	if report.CheckRuns > 0 {
		fmt.Fprintf(out, "The checks ran %d %s.\n", report.CheckRuns, plural(report.CheckRuns, "time", "times"))
	}
	if report.Created && report.Undo != "" {
		fmt.Fprintf(out, "To put the bookmarks back, for a line that you reject: %s\n", report.Undo)
	}
	for _, warning := range report.Warnings {
		fmt.Fprintf(errOut, "Warning: %s.\n", warning)
	}
}
