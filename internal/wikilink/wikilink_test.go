package wikilink

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

func TestTargetFindsTheTargetOfALink(t *testing.T) {
	for reference, want := range map[string]string{
		"widget-scheduler":                     "widget-scheduler",
		"[[widget-scheduler]]":                 "widget-scheduler",
		"[[widget-scheduler#Status API]]":      "widget-scheduler",
		"[[widget-scheduler|text]]":            "widget-scheduler",
		"[[widget-scheduler#Status API|text]]": "widget-scheduler",
		"#issue-name":                          "issue-name",
		"[[#Heading]]":                         "",
		"  [[design/example/README]]  ":        "design/example/README",
	} {
		if got := Target(reference); got != want {
			t.Errorf("Target(%q) = %q, want %q", reference, got, want)
		}
	}
}

func TestFindSkipsCodeAndMarksTableRows(t *testing.T) {
	lines := markdown.SplitLines("[[a]] `[[b]]`\n```\n[[c]]\n```\n| [[d|text]] |\n")

	found := Find(lines)

	want := []Found{{Line: 1, Link: "[[a]]"}, {Line: 5, Link: "[[d|text]]", InTable: true}}
	if !slices.Equal(want, found) {
		t.Errorf("Find: %+v, want %+v", found, want)
	}
}

func TestRewriteKeepsTheHeadingAndTheTextAndSkipsCode(t *testing.T) {
	content := "---\nparent: \"[[old]]\"\n---\n\nSee [[old#Plan|the plan]] and `[[old]]`.\n\n```\n[[old]]\n```\n[[#Heading]]\n"
	var inFrontmatter []bool

	got, changes := Rewrite(content, func(target string, frontmatter bool) (string, bool) {
		inFrontmatter = append(inFrontmatter, frontmatter)
		return "new", target == "old"
	})

	want := "---\nparent: \"[[new]]\"\n---\n\nSee [[new#Plan|the plan]] and `[[old]]`.\n\n```\n[[old]]\n```\n[[#Heading]]\n"
	if got != want {
		t.Errorf("Rewrite:\n%s\nwant:\n%s", got, want)
	}
	if len(changes) != 2 || changes[1] != (Change{Line: 5, From: "[[old#Plan|the plan]]", To: "[[new#Plan|the plan]]"}) {
		t.Errorf("changes: %+v", changes)
	}
	if !slices.Equal(inFrontmatter, []bool{true, false}) {
		t.Errorf("in the frontmatter: %v", inFrontmatter)
	}
}

func TestMatchGivesTheSameResultWithAndWithoutMaps(t *testing.T) {
	root := filepath.FromSlash("/repo")
	var files []string
	for _, f := range []string{"notes.md", "a/notes.md", "b/c/NOTES.md", "b/data.yaml", "design/widget-scheduler.md", "issues/TEMPLATE.md"} {
		files = append(files, filepath.Join(root, filepath.FromSlash(f)))
	}
	scanned, mapped := NewSet(root, files), NewSet(root, files)
	scanned.lookups = -1 << 30 // keep the list scan for every lookup of this test
	mapped.buildMaps()

	for _, target := range []string{"notes", "NOTES", "notes.md", "a/notes", "c/notes", "B/C/notes.md", "data.yaml",
		"b/data.yaml", "missing", "/notes", "design/widget-scheduler", "widget-scheduler", "issues/TEMPLATE"} {
		for _, all := range []bool{false, true} {
			want, got := scanned.Match(target, all), mapped.Match(target, all)
			if !slices.EqualFunc(want, got, func(a, b Candidate) bool { return a.Relative == b.Relative }) {
				t.Errorf("Match(%q, %v): scan %+v, maps %+v", target, all, want, got)
			}
		}
	}
	if scanned.exact != nil {
		t.Error("a few lookups built the maps")
	}
	if got := mapped.Match("notes", false); len(got) != 1 || got[0].Relative != "notes.md" {
		t.Errorf("an exact path from the root does not win: %+v", got)
	}
}

func TestRenameChangesEachLinkToAnOldNameOutsideCode(t *testing.T) {
	content := "[[unreleased-x]] [[changelog/Unreleased-X.md#Notes|the notes]] [[other]] `[[unreleased-x]]`\n" +
		"````md\n```\n[[unreleased-x]]\n```\n````\n[[unreleased-x]]\n"

	got, n := Rename(content, map[string]string{"unreleased-x": "0.0.107"})

	want := "[[0.0.107]] [[0.0.107#Notes|the notes]] [[other]] `[[unreleased-x]]`\n" +
		"````md\n```\n[[unreleased-x]]\n```\n````\n[[0.0.107]]\n"
	if got != want || n != 3 {
		t.Errorf("Rename = %q, %d\nwant %q, 3", got, n, want)
	}
}
