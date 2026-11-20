package tracker

import (
	"regexp"
	"strings"

	"github.com/runewake2/sisyphus/internal/markdown"
)

// Note is one dated entry of the Notes section of an issue.
type Note struct {
	Date string `json:"date"`
	// Author is the name after the date in "2026-10-23, alice: text", when there is one.
	Author string `json:"author,omitempty"`
	// Markdown is the text of the entry: the rest of its first line and the lines after it.
	Markdown string `json:"-"`
	HTML     string `json:"html"`
}

var (
	// A dated line is "2026-10-23: text", "- 2026-10-23: text", "2026-10-23, alice: text", or the
	// date in bold.
	noteLine = regexp.MustCompile(`^(?:[-*+]\s+)?(?:\*\*)?(\d{4}-\d{2}-\d{2})(?:\*\*)?(?:,\s*([^:*]{1,40}?))?\s*(?:\*\*)?\s*[:—–]\s*(.*)$`)
	// A dated heading is "### 2026-10-08 — deadline state".
	noteHeading = regexp.MustCompile(`^#{3,6}\s+(\d{4}-\d{2}-\d{2})\s*[:—–-]?\s*(.*)$`)
	notesHeader = regexp.MustCompile(`^##\s+Notes\s*#*\s*$`)
)

// Notes returns the dated entries of the Notes section in the order of the file. An entry runs from
// its dated line to the next dated line or the end of the section; text before the first dated
// line is not an entry.
func Notes(body string) []Note {
	var notes []Note
	var cur *Note
	var lines []string
	finish := func() {
		if cur != nil {
			cur.Markdown = strings.TrimSpace(strings.Join(lines, "\n"))
			notes = append(notes, *cur)
		}
		cur, lines = nil, nil
	}
	in := false
	var f markdown.Fence
	for _, line := range strings.Split(body, "\n") {
		code := f.InCode(line)
		if !code && strings.HasPrefix(line, "## ") {
			finish()
			in = notesHeader.MatchString(line)
			continue
		}
		if !in {
			continue
		}
		if !code {
			if m := noteHeading.FindStringSubmatch(line); m != nil {
				finish()
				cur, lines = &Note{Date: m[1]}, []string{"**" + m[2] + "**"}
				continue
			}
			if m := noteLine.FindStringSubmatch(line); m != nil {
				finish()
				cur, lines = &Note{Date: m[1], Author: strings.TrimSpace(m[2])}, []string{m[3]}
				continue
			}
		}
		if cur != nil {
			lines = append(lines, line)
		}
	}
	finish()
	return notes
}
