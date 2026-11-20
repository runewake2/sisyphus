package tracker

import (
	"fmt"
	"slices"

	"github.com/runewake2/sisyphus/internal/checks"
)

// Criterion is one checkbox item of the Acceptance criteria section. Its check is Command, or the
// script Script, or neither. Line is the line of the item in the file. Status is todo, in-progress
// ("[/]"), done, or cancelled ("[-]"). PassingSince, FailingSince, and LastRun are the results that
// sisyphus run-checks keeps on the line; Text leaves them out.
type Criterion struct {
	Text         string `json:"text"`
	Done         bool   `json:"done"`
	Status       string `json:"status"`
	Command      string `json:"command,omitempty"`
	Script       string `json:"script,omitempty"`
	Line         int    `json:"line"`
	PassingSince string `json:"passingSince,omitempty"`
	FailingSince string `json:"failingSince,omitempty"`
	LastRun      string `json:"lastRun,omitempty"`
}

var taskStatuses = map[byte]string{' ': "todo", 'x': "done", 'X': "done", '/': "in-progress", '-': "cancelled"}

// Script is one check script of the Checks section. Line is the line of its heading in the file.
type Script struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Lines    int    `json:"lines"`
	Line     int    `json:"line"`
}

// readChecks returns the criteria, the scripts, and the problems of the checks of body, as sisyphus
// run-checks and sisyphus lint read them. firstLine is the line in the file of body[0], from 1.
func readChecks(body []string, firstLine int) ([]Criterion, []Script, []string) {
	parsed, scripts, problems := checks.Parse(body)
	var criteria []Criterion
	for _, c := range parsed {
		criteria = append(criteria, Criterion{
			Text: c.Text, Done: c.Done, Status: taskStatuses[c.Status], Command: c.Command, Script: c.Script,
			Line: firstLine + c.Line, PassingSince: c.Results.PassingSince, FailingSince: c.Results.FailingSince,
			LastRun: c.Results.LastRun,
		})
	}
	var list []Script
	for _, s := range scripts {
		list = append(list, Script{Name: s.Name, Language: s.Language, Lines: len(s.Code), Line: firstLine + s.Line})
	}
	slices.SortFunc(list, func(a, b Script) int { return a.Line - b.Line })
	var messages []string
	for _, p := range problems {
		messages = append(messages, fmt.Sprintf("line %d: %s", firstLine+p.Line, p.Message))
	}
	return criteria, list, messages
}
