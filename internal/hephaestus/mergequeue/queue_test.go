package mergequeue

import (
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
	equalTasks(t, []string{"a", "b"}, must[[]string](t)(q.Add([]string{"a", "b", "a"}, "alice", now)))
	equalTasks(t, nil, must[[]string](t)(q.Add([]string{"b"}, "bob", now))) // in the queue already

	equalTasks(t, []string{"a", "b"}, must[[]string](t)(q.Take("line-1", now)))
	equalTasks(t, []string{"c"}, must[[]string](t)(q.Add([]string{"c"}, "", now)))
	// A second run takes only what the first did not.
	equalTasks(t, []string{"c"}, must[[]string](t)(q.Take("line-2", now)))
	equalTasks(t, []string{"a", "b", "c"}, tasksIn(t, q, Running))
}

func TestFinishRemovesTheHandledTasksAndPutsBackTheRest(t *testing.T) {
	q := OpenQueue(t.TempDir())
	now := time.Now()
	must[[]string](t)(q.Add([]string{"a", "b"}, "", now))
	must[[]string](t)(q.Take("line-1", now))
	must[[]string](t)(q.Add([]string{"c"}, "", now))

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
	must[[]string](t)(q.Add([]string{"a"}, "", now))
	must[[]string](t)(q.Take("line-1", now))

	equalTasks(t, []string{"a"}, must[[]string](t)(q.Add([]string{"a"}, "alice", now)))
	// The run that took it does not remove it: its new work is not in that run.
	if err := q.Finish("line-1", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	equalTasks(t, []string{"a"}, tasksIn(t, q, Queued))
}

func TestRemoveTakesTasksOutOfTheQueue(t *testing.T) {
	q := OpenQueue(t.TempDir())
	must[[]string](t)(q.Add([]string{"a", "b"}, "", time.Now()))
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
			if _, err := q.Add([]string{name}, "", time.Now()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got := tasksIn(t, q, Queued)
	slices.Sort(got)
	equalTasks(t, names, got)
}
