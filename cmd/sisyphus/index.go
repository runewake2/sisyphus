package main

import (
	"fmt"
	"sync"

	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/issues"
)

// traceRead is nil except in tests, which count the reads of one command with it.
var traceRead func(path string)

// traceMu serializes the calls of traceRead, because Index.Preload reads files on several goroutines.
var traceMu sync.Mutex

func trace(path string) {
	if traceRead != nil {
		traceMu.Lock()
		defer traceMu.Unlock()
		traceRead(path)
	}
}

// findIssue finds the one issue that name gives, and suggests names when no issue matches.
func findIssue(x *issues.Index, name string) (issues.File, error) {
	match, found, err := x.Match(name)
	if err != nil {
		return issues.File{}, err
	}
	if !found {
		return issues.File{}, fmt.Errorf("No issue named '%s' in %s.%s", name, stateDirectoryList, suggestIssues(x, name))
	}
	return match, nil
}

// loadIssue finds the issue that reference gives and returns its full name, its file, and its document.
func loadIssue(x *issues.Index, reference string) (string, issues.File, *issuefile.Document, error) {
	issue, err := findIssue(x, issues.Name(reference))
	if err != nil {
		return "", issues.File{}, nil, err
	}
	doc, err := x.Document(issue)
	return issue.Name, issue, doc, err
}

// newIndex returns the index of the tracker at root, with the reads traced.
func newIndex(root string) *issues.Index {
	x := issues.NewIndex(root)
	x.Trace = trace
	return x
}
