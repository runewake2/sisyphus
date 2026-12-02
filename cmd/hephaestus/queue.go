package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/runewake2/sisyphus/internal/hephaestus/mergeorder"
	"github.com/runewake2/sisyphus/internal/hephaestus/mergequeue"
	"github.com/runewake2/sisyphus/internal/hephaestus/mq"
	"github.com/runewake2/sisyphus/internal/hephaestus/repo"
	"github.com/runewake2/sisyphus/internal/hephaestus/watch"
)

func queueCommand(w workspace, findRepo func() (repo.Repo, error)) *cobra.Command {
	var remove, asJSON bool
	var onto string
	cmd := &cobra.Command{
		Use:   "queue [<task>...]",
		Short: "Add tasks to the queue of the merge queue, or list the queue.",
		Long: "Add each task to the queue of the merge queue: a sisyphus issue with the bookmark of its work. The " +
			"queue is in the shared hephaestus directory of the repo, so a task that one workspace adds is in the " +
			"queue of every workspace at once. Each entry keeps the bookmark and the dependencies of the task, so that a " +
			"run whose tracker does not have the issue yet, because it is only on the bookmark, can merge it. " +
			"hephaestus merge-queue --queued takes every task that waits, and " +
			"merges them in batches, so that work that does not conflict shares one run of the checks. Each task " +
			"that the run merges or leaves out leaves the queue: add it again after a fix. A task that a run took " +
			"already goes back into the queue, for a later run with its new work.\n\n" +
			"A task can be in progress: the merge queue closes its issue on the line that has its work, when the " +
			"line passes the checks. hephaestus watch announces only a close, so for a task that is not closed, " +
			"the queue broadcasts bookmark-ready itself, when the message queue runs, and the reviewers start.\n\n" +
			"Without tasks, list the queue: each task, its state (queued, or running in the run that took it), " +
			"and who added it. --remove takes tasks out of the queue.",
		Example: "  hephaestus queue fix-login-bug add-dark-mode\n" +
			"  hephaestus queue\n" +
			"  hephaestus queue --remove fix-login-bug\n" +
			"  hephaestus merge-queue --queued --batch 8 --checks 'go test ./...'",
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := findRepo()
			if err != nil {
				return err
			}
			q := mergequeue.OpenQueue(r.SharedDir())
			switch {
			case remove:
				if len(args) == 0 {
					return errors.New("Give the tasks to take out of the queue.")
				}
				removed, err := q.Remove(args)
				if err != nil {
					return err
				}
				for _, task := range args {
					if !slices.Contains(removed, task) {
						fmt.Fprintf(cmd.ErrOrStderr(), "Warning: %s is not in the queue.\n", task)
					}
				}
			case len(args) > 0:
				tasks, err := resolveTasks(w.directory(), args)
				if err != nil {
					return err
				}
				for _, task := range tasks {
					if task.Bookmark == "" {
						return fmt.Errorf("The task %s has no bookmark: the merge queue merges the bookmark of a task. Set it with: sisyphus update %s --bookmark <bookmark>", task.Name, task.Name)
					}
				}
				added, err := q.Add(tasks, os.Getenv("SISYPHUS_OWNER"), time.Now())
				if err != nil {
					return err
				}
				for _, task := range tasks {
					if !slices.Contains(added, task.Name) {
						fmt.Fprintf(cmd.ErrOrStderr(), "%s is in the queue already.\n", task.Name)
					}
				}
				announceReady(cmd, r, tasks, onto)
			}
			entries, err := q.List()
			if err != nil {
				return err
			}
			if asJSON {
				if entries == nil {
					entries = []mergequeue.Entry{}
				}
				return writeJSON(cmd.OutOrStdout(), entries)
			}
			printQueue(cmd, entries)
			return nil
		},
	}
	cmd.Flags().BoolVar(&remove, "remove", false, "Take the tasks out of the queue.")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the queue as JSON.")
	cmd.Flags().StringVar(&onto, "onto", "main", "The base: the queue does not announce a bookmark whose work the base has already.")
	return cmd
}

// announceReady broadcasts bookmark-ready for each task that is not closed and whose bookmark has
// work that onto does not have. With no message queue, it does nothing: the reviews then wait for a
// human.
func announceReady(cmd *cobra.Command, r repo.Repo, tasks []mergeorder.Task, onto string) {
	var ready []watch.Event
	v := vcsRepo{r: r, base: onto}
	for _, task := range tasks {
		if task.State == "closed" {
			continue // hephaestus watch announced its close
		}
		if head, ok := v.Head(task.Bookmark); ok && !v.InBase(head) {
			ready = append(ready, watch.Ready(task.Name, task.Bookmark, head, onto))
		}
	}
	if len(ready) == 0 {
		return
	}
	client, err := mq.Connect(r.SharedDir())
	if errors.Is(err, mq.ErrNotRunning) {
		return
	} else if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: no bookmark-ready was sent: %v\n", err)
		return
	}
	for _, e := range ready {
		if _, err := client.Send(e.Message("hephaestus-queue")); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not broadcast bookmark-ready for %s: %v\n", e.Issue, err)
			continue
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "bookmark-ready %s\n", e.Issue)
	}
}

func printQueue(cmd *cobra.Command, entries []mergequeue.Entry) {
	if len(entries) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "The queue is empty.")
		return
	}
	tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "task\tstate\tby\tqueued")
	for _, e := range entries {
		state := e.State
		if e.State == mergequeue.Running {
			state += " (" + e.Run + ")"
		}
		by := e.By
		if by == "" {
			by = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", e.Task, state, by, e.Queued.Local().Format("2006-01-02 15:04"))
	}
	tw.Flush()
}
