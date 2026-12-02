package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/runewake2/sisyphus/internal/hephaestus/mergequeue"
)

// queue returns the entries of the queue of the repo.
func (r *testRepo) queue() []mergequeue.Entry {
	r.t.Helper()
	var entries []mergequeue.Entry
	if err := json.Unmarshal([]byte(r.mustRun("queue", "--json").output), &entries); err != nil {
		r.t.Fatal(err)
	}
	return entries
}

func queuedTasks(entries []mergequeue.Entry) []string {
	var tasks []string
	for _, e := range entries {
		tasks = append(tasks, e.Task+":"+e.State)
	}
	return tasks
}

func TestTheQueueAddsListsAndRemovesTasks(t *testing.T) {
	r := newMergeRepo(t, "one-task-work", "two-task-work", "no-bookmark-yet")
	r.branch("ai/one", "main", "2026-10-01T10:00:00", map[string]string{"one.txt": "1\n"})
	r.branch("ai/two", "main", "2026-10-02T10:00:00", map[string]string{"two.txt": "2\n"})
	r.task("one-task-work", "ai/one")
	r.task("two-task-work", "ai/two")

	res := r.mustRun("queue", "one-task-work", "two-task-work")
	contains(t, res.output, "one-task-work")
	contains(t, res.output, "queued")
	contains(t, r.mustRun("queue", "one-task-work").errors, "one-task-work is in the queue already")
	equalStrings(t, []string{"one-task-work:queued", "two-task-work:queued"}, queuedTasks(r.queue()))

	res = r.run("queue", "no-bookmark-yet")
	equal(t, 1, res.exit)
	contains(t, res.errors, "has no bookmark")
	res = r.run("queue", "no-such-task")
	equal(t, 1, res.exit)

	r.mustRun("queue", "--remove", "one-task-work")
	equalStrings(t, []string{"two-task-work:queued"}, queuedTasks(r.queue()))
	contains(t, r.mustRun("queue", "--remove", "one-task-work").errors, "one-task-work is not in the queue")
}

func TestTheMergeQueueTestsTheQueueInOneBatch(t *testing.T) {
	names := []string{"one", "two", "three", "four", "five"}
	var issues []string
	for _, name := range names {
		issues = append(issues, name+"-task-work")
	}
	r := newMergeRepo(t, issues...)
	for i, name := range names {
		r.branch("ai/"+name, "main", fmt.Sprintf("2026-10-%02dT10:00:00", i+1), map[string]string{name + ".txt": name + "\n"})
	}
	for _, name := range names {
		r.task(name+"-task-work", "ai/"+name)
	}
	r.mustRun(append([]string{"queue"}, issues[:4]...)...)
	checks, runs := countingChecks(t)

	// The fifth task comes from the arguments; the queue gives the other four.
	report := r.mergeQueue("five-task-work", "--queued", "--batch", "8", "--name", "mq/test", "--checks", checks)

	equal(t, 5, len(report.Merged))
	equal(t, 1, runs())
	equal(t, 1, report.CheckRuns)
	equal(t, 0, len(r.queue()))
	equal(t, "", r.gitOut("log", "--format=%s", "mq/test..ai/five"))
}

func TestATaskThatTheRunLeavesOutLeavesTheQueue(t *testing.T) {
	r := newMergeRepo(t, "good-task-work", "bad-task-work")
	r.branch("ai/good", "main", "2026-10-01T10:00:00", map[string]string{"good.txt": "ok\n"})
	r.branch("ai/bad", "main", "2026-10-02T10:00:00", map[string]string{"bad.txt": "broken\n"})
	r.task("good-task-work", "ai/good")
	r.task("bad-task-work", "ai/bad")
	r.mustRun("queue", "good-task-work", "bad-task-work")

	report := r.mergeQueueExit(2, "--queued", "--batch", "8", "--name", "mq/test", "--checks", "test ! -e bad.txt")

	equalStrings(t, []string{"ai/good"}, mergedBookmarks(report))
	equal(t, 0, len(r.queue()))
	contains(t, r.showIssue("bad-task-work")["body"].(string), "the merge queue left the work of this task (ai/bad) out of mq/test")
}

func TestAnEmptyQueueIsNothingToDo(t *testing.T) {
	r := newMergeRepo(t)
	res := r.mustRun("merge-queue", "--queued")
	contains(t, res.output, "The queue is empty: nothing to do")
	equal(t, 1, r.run("merge-queue").exit)
}

func TestTheTasksWaitAgainWhenTheRunCannotHappen(t *testing.T) {
	r := newMergeRepo(t, "one-task-work")
	r.branch("ai/one", "main", "2026-10-01T10:00:00", map[string]string{"one.txt": "1\n"})
	r.task("one-task-work", "ai/one")
	r.mustRun("queue", "one-task-work")

	res := r.run("merge-queue", "--queued", "--onto", "no-such-base", "--name", "mq/test")

	equal(t, 1, res.exit)
	equalStrings(t, []string{"one-task-work:queued"}, queuedTasks(r.queue()))
}

func TestTheMergeQueueAgentTakesTheQueueWithAnEmptyRequest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test role runs sh")
	}
	if err := buildHephaestusOnce(); err != nil {
		t.Fatal(err)
	}
	r := newMergeRepo(t, "first-task-work", "second-task-work", "land-the-queue")
	r.write("hephaestus/roles/merge-queue.md", toolRoleFile("merge-queue", "hephaestus merge-queue --from-message --queued --batch 8", "", ""))
	r.commit("role")
	startQueue(t, r)
	r.branch("ai/first", "main", "2026-10-10T10:00:00", map[string]string{"first.txt": "1\n"})
	r.branch("ai/second", "main", "2026-10-11T10:00:00", map[string]string{"second.txt": "2\n"})
	r.task("first-task-work", "ai/first")
	r.task("second-task-work", "ai/second")
	r.mustRun("queue", "first-task-work", "second-task-work")
	r.mustRun("messages", "send", "--from", "alice", "--role", "merge-queue", "--kind", "task", "--issue", "land-the-queue",
		"--data", `{"name": "mq/agent"}`, "Land the queue.")

	results := r.runAgent("merge-queue")

	equal(t, "done", results[0].Status)
	equal(t, "2", r.gitOut("rev-list", "--count", "main..mq/agent"))
	equal(t, 0, len(r.queue()))
}

func TestAQueuedTaskMergesWhenTheTrackerOfTheRunDoesNotHaveIt(t *testing.T) {
	r := newMergeRepo(t, "base-task-work", "top-task-work")
	r.branch("ai/base", "main", "2026-10-02T10:00:00", map[string]string{"base.txt": "base\n"})
	r.branch("ai/top", "main", "2026-10-01T10:00:00", map[string]string{"top.txt": "top\n"})
	r.task("base-task-work", "ai/base")
	r.task("top-task-work", "ai/top", "base-task-work")
	r.mustRun("queue", "top-task-work", "base-task-work")
	// The implementer closed the issues in its own workspace: the tracker of the run does not have them.
	for _, name := range []string{"base-task-work", "top-task-work"} {
		if err := os.Remove(filepath.Join(r.root, "issues", "closed", name+".md")); err != nil {
			t.Fatal(err)
		}
	}

	report := r.mergeQueue("--queued", "--batch", "8", "--name", "mq/test")

	// ai/top is older, but the dependency from the queue puts ai/base first.
	equalStrings(t, []string{"ai/base", "ai/top"}, mergedBookmarks(report))
	equal(t, 0, len(r.queue()))
}
