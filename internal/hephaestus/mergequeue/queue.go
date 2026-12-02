package mergequeue

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// QueueFile is the name of the queue of tasks in the shared directory of the repo. Each workspace of
// the repo sees it at once, also before its work merges.
const QueueFile = "merge-queue.json"

// The states of an entry of the queue.
const (
	Queued  = "queued"  // it waits for a run
	Running = "running" // a run took it
)

// Entry is one task in the queue.
type Entry struct {
	Task   string    `json:"task"`
	State  string    `json:"state"`
	By     string    `json:"by,omitempty"`
	Queued time.Time `json:"queued"`
	// Run is the line of the run that took the task, and Since when it took it.
	Run   string    `json:"run,omitempty"`
	Since time.Time `json:"since,omitzero"`
}

// Queue is the queue of tasks that wait for the merge queue, in the file Path. Each change reads and
// writes the file under a lock, so that workspaces can add tasks while a run takes them.
type Queue struct {
	Path string
}

// OpenQueue returns the queue in the shared directory dir.
func OpenQueue(dir string) Queue {
	return Queue{Path: filepath.Join(dir, QueueFile)}
}

// List returns the entries, oldest first.
func (q Queue) List() ([]Entry, error) {
	return q.read()
}

// Add puts each task at the end of the queue, and returns the tasks that were not in it yet. A
// task that a run took already goes back into the queue: its run may not have its latest work.
func (q Queue) Add(tasks []string, by string, now time.Time) (added []string, err error) {
	err = q.change(func(entries []Entry) []Entry {
		for _, task := range tasks {
			i := slices.IndexFunc(entries, func(e Entry) bool { return e.Task == task })
			switch {
			case i < 0:
				entries = append(entries, Entry{Task: task, State: Queued, By: by, Queued: now})
				added = append(added, task)
			case entries[i].State == Running:
				entries[i] = Entry{Task: task, State: Queued, By: by, Queued: now}
				added = append(added, task)
			}
		}
		return entries
	})
	return added, err
}

// Remove takes each task out of the queue, and returns the tasks that were in it.
func (q Queue) Remove(tasks []string) (removed []string, err error) {
	err = q.change(func(entries []Entry) []Entry {
		var kept []Entry
		for _, e := range entries {
			if slices.Contains(tasks, e.Task) {
				removed = append(removed, e.Task)
			} else {
				kept = append(kept, e)
			}
		}
		return kept
	})
	return removed, err
}

// Take gives the tasks that wait, and only those, to the run: they are running until Finish. A
// second run at the same time takes none of them.
func (q Queue) Take(run string, now time.Time) (tasks []string, err error) {
	err = q.change(func(entries []Entry) []Entry {
		for i, e := range entries {
			if e.State == Queued {
				entries[i].State, entries[i].Run, entries[i].Since = Running, run, now
				tasks = append(tasks, e.Task)
			}
		}
		return entries
	})
	return tasks, err
}

// Finish ends the part of run in the queue. done names the tasks that the run handled: merged, or
// left out with a note. They leave the queue. The other tasks of the run wait again, for example
// when the run could not happen.
func (q Queue) Finish(run string, done []string) error {
	return q.change(func(entries []Entry) []Entry {
		var kept []Entry
		for _, e := range entries {
			if e.State == Running && e.Run == run {
				if slices.Contains(done, e.Task) {
					continue
				}
				e.State, e.Run, e.Since = Queued, "", time.Time{}
			}
			kept = append(kept, e)
		}
		return kept
	})
}

func (q Queue) read() ([]Entry, error) {
	data, err := os.ReadFile(q.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("The queue %s is not valid JSON: %v.", q.Path, err)
	}
	return entries, nil
}

// change applies f to the entries under the lock of the queue, and writes the result.
func (q Queue) change(f func([]Entry) []Entry) error {
	if err := os.MkdirAll(filepath.Dir(q.Path), 0o755); err != nil {
		return err
	}
	unlock, err := lockFile(q.Path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	entries, err := q.read()
	if err != nil {
		return err
	}
	entries = f(entries)
	if entries == nil {
		entries = []Entry{}
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(q.Path), "."+QueueFile+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // nothing to remove after the rename
	if _, err := temp.Write(append(data, '\n')); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), q.Path)
}

// lockFile takes the lock path: a file that only one process can create. A change of the queue holds
// it for milliseconds, so a lock older than lockStale is from a process that died.
func lockFile(path string) (func(), error) {
	const wait, stale, retry = 10 * time.Second, time.Minute, 20 * time.Millisecond
	deadline := time.Now().Add(wait)
	for {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(file, "pid %d since %s\n", os.Getpid(), time.Now().Format(time.RFC3339))
			file.Close()
			return func() { os.Remove(path) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("Cannot take the lock %s: %w", path, err)
		}
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) > stale {
			os.Remove(path)
			continue
		}
		if time.Now().After(deadline) {
			holder, _ := os.ReadFile(path)
			return nil, fmt.Errorf("Another command holds the lock %s (%s). Try again. If no hephaestus command runs, remove the file.", path, strings.TrimSpace(string(holder)))
		}
		time.Sleep(retry)
	}
}
