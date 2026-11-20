package tracker

import (
	"bufio"
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// EventKind names what a commit did to an issue file.
type EventKind string

const (
	EventCreated EventKind = "created"
	EventState   EventKind = "state"
	EventEdited  EventKind = "edited"
	EventMoved   EventKind = "moved"
	EventDeleted EventKind = "deleted"
)

// Event is one change of an issue file in the git history of the tracker.
type Event struct {
	Issue string    `json:"issue"`
	Time  string    `json:"time"`
	Kind  EventKind `json:"kind"`
	// From and To are states: To for created, From and To for state and moved, From for edited and
	// deleted.
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
	Commit  string `json:"commit"`
	Subject string `json:"subject,omitempty"`
}

// rawEvent is an Event before its name, which can be an old name, resolves to an issue.
type rawEvent struct {
	Event
	name string
	when time.Time
}

// History is every change of every issue file, read at one commit.
type History struct {
	// Ref is the commit that the history was read at. It is empty when the tracker is not in a git repo.
	Ref    string
	events []rawEvent
}

// HistoryRef returns the commit of main, or of HEAD when main does not exist, in the repo that holds
// root. land-issues publishes each issue change on main, so main has the newest history.
func HistoryRef(root string) string {
	for _, ref := range []string{"main", "HEAD"} {
		out, err := git(root, "rev-parse", "--verify", "-q", ref+"^{commit}")
		if err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return ""
}

// ReadHistory reads the changes of the issue files at the commit ref.
func ReadHistory(root, ref string) (*History, error) {
	h := &History{Ref: ref}
	if ref == "" {
		return h, nil
	}
	top, err := git(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return h, nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	// The toplevel from git is a resolved path, so resolve root the same way before Rel.
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	rel, err := filepath.Rel(strings.TrimSpace(string(top)), abs)
	if err != nil {
		return nil, err
	}
	// git runs in root, so "." is the tracker; the paths in the output are relative to the toplevel.
	out, err := git(root, "-c", "core.quotePath=false", "log", ref, "-M", "--name-status", "--format=C %h%x09%aI%x09%s", "--", ".")
	if err != nil {
		return nil, err
	}
	h.events = parseHistory(out, filepath.ToSlash(rel))
	return h, nil
}

// change is one --name-status line for one file name. from and to are states.
type change struct {
	status   byte
	from, to string
}

// parseHistory reads "git log --name-status" output into events, newest commit first.
func parseHistory(out []byte, rel string) []rawEvent {
	prefix := strings.TrimSuffix(rel, "/") + "/"
	if rel == "." || rel == "" {
		prefix = ""
	}
	split := func(path string) (state, name string, ok bool) {
		rest, ok := strings.CutPrefix(path, prefix)
		if !ok || !strings.HasSuffix(rest, ".md") {
			return "", "", false
		}
		state, name, ok = strings.Cut(strings.TrimSuffix(rest, ".md"), "/")
		if !ok || !slices.Contains(States, state) {
			return "", "", false
		}
		return state, name, true
	}

	var events []rawEvent
	var head Event
	var when time.Time
	var order []string
	changes := map[string][]change{}
	flush := func() {
		for _, name := range order {
			for _, e := range eventsOf(changes[name]) {
				e.Commit, e.Subject, e.Time = head.Commit, head.Subject, head.Time
				events = append(events, rawEvent{Event: e, name: name, when: when})
			}
		}
		order, changes = nil, map[string][]change{}
	}
	add := func(name string, c change) {
		if _, seen := changes[name]; !seen {
			order = append(order, name)
		}
		changes[name] = append(changes[name], c)
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if rest, ok := strings.CutPrefix(line, "C "); ok {
			flush()
			parts := append(strings.SplitN(rest, "\t", 3), "", "")
			when, _ = time.Parse(time.RFC3339, parts[1])
			head = Event{Commit: parts[0], Time: when.UTC().Format(time.RFC3339), Subject: parts[2]}
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 || fields[0] == "" {
			continue
		}
		switch status := fields[0][0]; status {
		case 'R', 'C':
			if len(fields) < 3 {
				continue
			}
			fromState, fromName, okFrom := split(fields[1])
			toState, toName, okTo := split(fields[2])
			switch {
			case okFrom && okTo && status == 'C':
				add(toName, change{status: 'A', to: toState})
			case okFrom && okTo:
				add(toName, change{status: 'R', from: fromState, to: toState})
			case okTo:
				add(toName, change{status: 'A', to: toState})
			case okFrom && status == 'R':
				add(fromName, change{status: 'D', from: fromState})
			}
		case 'A', 'M', 'D':
			state, name, ok := split(fields[1])
			if !ok {
				continue
			}
			if status == 'A' {
				add(name, change{status: 'A', to: state})
			} else {
				add(name, change{status: status, from: state})
			}
		}
	}
	flush()
	return events
}

// eventsOf turns the changes of one file name in one commit into events. git reports a move with a
// large edit as a delete and an add, so a delete and an add of one name are one state change.
func eventsOf(cs []change) []Event {
	var added, deleted *change
	var out []Event
	for i := range cs {
		switch c := &cs[i]; c.status {
		case 'A':
			added = c
		case 'D':
			deleted = c
		case 'M':
			out = append(out, Event{Kind: EventEdited, From: c.from})
		case 'R':
			kind := EventState
			if c.from == c.to {
				kind = EventMoved
			}
			out = append(out, Event{Kind: kind, From: c.from, To: c.to})
		}
	}
	switch {
	case added != nil && deleted != nil && added.to != deleted.from:
		out = append(out, Event{Kind: EventState, From: deleted.from, To: added.to})
	case added != nil && deleted != nil:
		out = append(out, Event{Kind: EventEdited, From: added.to})
	case added != nil:
		out = append(out, Event{Kind: EventCreated, To: added.to})
	case deleted != nil:
		out = append(out, Event{Kind: EventDeleted, From: deleted.from})
	}
	return out
}

// ApplyHistory resolves the events to issues and sets Events, Started, and Changed. A name from an
// old path resolves as a link does, so an issue that moved to a project directory keeps its history.
func (t *Tracker) ApplyHistory(h *History) {
	t.Events = []Event{}
	for _, issue := range t.Issues {
		issue.Started, issue.Changed = "", ""
	}
	for _, raw := range h.events {
		issue := t.Resolve(raw.name)
		if issue == nil {
			continue
		}
		// An event before the creation date belongs to an older file that had the same name.
		if issue.Created != "" && raw.when.UTC().Format(time.DateOnly) < issue.Created {
			continue
		}
		e := raw.Event
		e.Issue = issue.Name
		t.Events = append(t.Events, e)
	}
	// git log gives the newest commit first; a stable sort keeps the order inside one commit.
	slices.SortStableFunc(t.Events, func(a, b Event) int { return strings.Compare(b.Time, a.Time) })
	for _, e := range t.Events {
		issue := t.byName[e.Issue]
		if issue.Changed == "" {
			issue.Changed = e.Time
		}
		if e.To == "in-progress" && (e.Kind == EventState || e.Kind == EventCreated) {
			issue.Started = e.Time
		}
	}
}

func git(dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	return cmd.Output()
}
