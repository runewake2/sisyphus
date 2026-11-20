package tracker

import (
	"fmt"
	"slices"
	"testing"
)

func TestNotesReadsEveryDatedForm(t *testing.T) {
	body := "# T\n\n## Context\n\n2026-01-01: not a note, wrong section\n\n## Notes\n\nIntro text.\n\n" +
		"2026-10-01: First note.\nIt continues.\n\n" +
		"- 2026-10-02: A list note.\n" +
		"2026-10-03, alice: With an author.\n" +
		"- **2026-10-04**: Bold date.\n" +
		"### 2026-10-05 — A heading\n\nBody of the heading.\n\n" +
		"```\n2026-10-06: inside code\n```\n\n" +
		"## Resolution\n\n2026-10-07: not a note\n"
	var got []string
	for _, n := range Notes(body) {
		got = append(got, fmt.Sprintf("%s|%s|%s", n.Date, n.Author, n.Markdown))
	}
	want := []string{
		"2026-10-01||First note.\nIt continues.",
		"2026-10-02||A list note.",
		"2026-10-03|alice|With an author.",
		"2026-10-04||Bold date.",
		"2026-10-05||**A heading**\n\nBody of the heading.\n\n```\n2026-10-06: inside code\n```",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
