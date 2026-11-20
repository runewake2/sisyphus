package markdown

import (
	"slices"
	"testing"
)

func TestOutsideCodeFencesFollowsCommonMark(t *testing.T) {
	lines := SplitLines("a\n````md\n```\nb\n```\n````\nc\n~~~\n```\n~~~~\nd\n``` x ` y\ne\n")

	var outside []string
	for _, i := range OutsideCodeFences(lines) {
		outside = append(outside, lines[i])
	}

	if want := []string{"a", "c", "d", "``` x ` y", "e"}; !slices.Equal(want, outside) {
		t.Errorf("outside the fences: %q, want %q", outside, want)
	}
}

func TestSectionEndsAtTheNextHeadingOfTheSameLevel(t *testing.T) {
	lines := SplitLines("# Title\n\n## Summary\n\nText.\n\n### Detail\n\nMore.\n\n## Notes\n\n```\n## not a heading\n```\n")

	section, ok := Section(lines, "summary")
	if !ok || !slices.Equal(section, []string{"", "Text.", "", "### Detail", "", "More.", ""}) {
		t.Errorf("Summary: %q, %v", section, ok)
	}
	if _, ok := Section(lines, "not a heading"); ok {
		t.Error("a heading in a code block counts")
	}
	if got := Headings(lines); !slices.Equal(got, []string{"Title", "Summary", "Detail", "Notes"}) {
		t.Errorf("Headings: %q", got)
	}
}
