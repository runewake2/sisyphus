package mergequeue

import (
	"github.com/runewake2/sisyphus/internal/hephaestus/mergeorder"
	"slices"
	"sync"
	"testing"
	"time"
)

func tasksIn(t *testing.T, q Queue, state string) []string {
	t.Helper()
	entries, err := q.List()
	if err != nil {
		t.Fatal(err)
	}
	var tasks []string
	for _, e := range entries {
		if e.State == state {
			tasks = append(tasks, e.Task)
		}
	}
	return tasks
}

// tasks returns a task with a bookmark for each name.
func tasks(names ...string) []mergeorder.Task {
	var list []mergeorder.Task
	for _, name := range names {
		list = append(list, mergeorder.Task{Name: name, Bookmark: "ai/" + name})
	}
	return list
}

func names(entries []Entry) []string {
	var list []string
	for _, e := range entries {
		list = append(list, e.Task)
	}
	return list
}

// must returns a function that fails the test on an error, and returns the value.
func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func equalTasks(t *testing.T, want, got []string) {
	t.Helper()
	if !slices.Equal(want, got) {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestARunTakesTheWaitingTasksOnce(t *testing.T) {
	q := OpenQueue(t.TempDir())
	now := time.Now()
	equalTasks(t, []string{"a", "b"}, must[[]string](t)(q.Add(tasks("a", "b", "a"), "alice", now)))
	equalTasks(t, nil, must[[]string](t)(q.Add(tasks("b"), "bob", now))) // in the queue already

	equalTasks(t, []string{"a", "b"}, names(must[[]Entry](t)(q.Take("line-1", now))))
	equalTasks(t, []string{"c"}, must[[]string](t)(q.Add(tasks("c"), "", now)))
	// A second run takes only what the first did not.
	equalTasks(t, []string{"c"}, names(must[[]Entry](t)(q.Take("line-2", now))))
	equalTasks(t, []string{"a", "b", "c"}, tasksIn(t, q, Running))
}

func TestFinishRemovesTheHandledTasksAndPutsBackTheRest(t *testing.T) {
	q := OpenQueue(t.TempDir())
	now := time.Now()
	must[[]string](t)(q.Add(tasks("a", "b"), "", now))
	must[[]Entry](t)(q.Take("line-1", now))
	must[[]string](t)(q.Add(tasks("c"), "", now))

	if err := q.Finish("line-1", []string{"a"}); err != nil {
		t.Fatal(err)
	}

	equalTasks(t, []string{"b", "c"}, tasksIn(t, q, Queued))
	equalTasks(t, nil, tasksIn(t, q, Running))
	entries := must[[]Entry](t)(q.List())
	if entries[0].Run != "" || !entries[0].Since.IsZero() {
		t.Errorf("a task that waits again has no run: %+v", entries[0])
	}
}

func TestATaskThatARunTookCanBeAddedAgain(t *testing.T) {
	q := OpenQueue(t.TempDir())
	now := time.Now()
	must[[]string](t)(q.Add(tasks("a"), "", now))
	must[[]Entry](t)(q.Take("line-1", now))

	equalTasks(t, []string{"a"}, must[[]string](t)(q.Add(tasks("a"), "alice", now)))
	// The run that took it does not remove it: its new work is not in that run.
	if err := q.Finish("line-1", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	equalTasks(t, []string{"a"}, tasksIn(t, q, Queued))
}

func TestRemoveTakesTasksOutOfTheQueue(t *testing.T) {
	q := OpenQueue(t.TempDir())
	must[[]string](t)(q.Add(tasks("a", "b"), "", time.Now()))
	equalTasks(t, []string{"a"}, must[[]string](t)(q.Remove([]string{"a", "x"})))
	equalTasks(t, []string{"b"}, tasksIn(t, q, Queued))
}

func TestChangesAtTheSameTimeLoseNoTask(t *testing.T) {
	q := OpenQueue(t.TempDir())
	var wg sync.WaitGroup
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	for _, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := q.Add(tasks(name), "", time.Now()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got := tasksIn(t, q, Queued)
	slices.Sort(got)
	equalTasks(t, names, got)
}

func TestAnEntryKeepsTheBookmarkTheDependenciesAndTheState(t *testing.T) {
	q := OpenQueue(t.TempDir())
	task := mergeorder.Task{Name: "a", State: "open", Bookmark: "ai/a", DependsOn: []mergeorder.Dependency{{Name: "b", State: "closed"}}}
	must[[]string](t)(q.Add([]mergeorder.Task{task}, "", time.Now()))
	// Adding a task that waits takes its new bookmark.
	task.Bookmark, task.State = "ai/a-2", "in-progress"
	equalTasks(t, nil, must[[]string](t)(q.Add([]mergeorder.Task{task}, "", time.Now())))

	taken := must[[]Entry](t)(q.Take("line-1", time.Now()))
	if len(taken) != 1 || taken[0].Bookmark != "ai/a-2" || taken[0].IssueState != "in-progress" || len(taken[0].DependsOn) != 1 || taken[0].DependsOn[0] != (mergeorder.Dependency{Name: "b", State: "closed"}) {
		t.Errorf("want the bookmark ai/a-2, the state in-progress, and the dependency b, got %+v", taken)
	}
}
