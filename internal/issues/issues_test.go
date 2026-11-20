package issues

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// tracker writes an issue file for each "<state>/<name>" in files, with the given frontmatter lines.
func tracker(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for file, front := range files {
		path := filepath.Join(root, "issues", filepath.FromSlash(file)+".md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("---\n"+front+"\n---\n\n# Title\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestMatchFindsAnIssueByItsFullNameOrItsFileName(t *testing.T) {
	x := NewIndex(tracker(t, map[string]string{"open/web/fix-login-bug": "state: open", "closed/fix-login-loop": "state: closed"}))

	for _, name := range []string{"web/fix-login-bug", "fix-login-bug", "FIX-LOGIN-BUG"} {
		issue, found, err := x.Match(name)
		if err != nil || !found || issue.Name != "web/fix-login-bug" || issue.State != "open" {
			t.Errorf("Match(%q) = %+v, %v, %v", name, issue, found, err)
		}
	}
	if _, found, err := x.Match("missing-issue"); found || err != nil {
		t.Errorf("a missing issue: found %v, %v", found, err)
	}
	equalNames(t, []string{"fix-login-loop", "web/fix-login-bug"}, x.All())
}

func TestMatchRefusesAFileNameThatTwoIssuesHave(t *testing.T) {
	x := NewIndex(tracker(t, map[string]string{"open/web/fix-login-bug": "", "open/api/fix-login-bug": ""}))

	_, _, err := x.Match("fix-login-bug")

	if err == nil || !strings.Contains(err.Error(), "api/fix-login-bug, web/fix-login-bug") {
		t.Errorf("err = %v", err)
	}
}

func TestOpenDependenciesAndOpenSubIssuesBlockAnIssue(t *testing.T) {
	x := NewIndex(tracker(t, map[string]string{
		"open/auth-overhaul":        "state: open",
		"open/split-login-form":     "state: open\nparent: \"[[auth-overhaul]]\"\ndepends-on: [\"[[fix-login-bug]]\", \"[[old-login-form]]\"]",
		"in-progress/fix-login-bug": "state: in-progress",
		"closed/old-login-form":     "state: closed\nparent: \"[[auth-overhaul]]\"",
	}))
	split, _, _ := x.Match("split-login-form")
	doc, err := x.Header(split)
	if err != nil {
		t.Fatal(err)
	}

	if got := OpenDependencies(x, doc); !slices.Equal(got, []string{"fix-login-bug"}) {
		t.Errorf("OpenDependencies = %q", got)
	}
	if !IsBlocked(x, doc) {
		t.Error("an open depends-on issue does not block")
	}
	if parents := ParentsWithOpenSubIssues(x); !parents["auth-overhaul"] || len(parents) != 1 {
		t.Errorf("ParentsWithOpenSubIssues = %v", parents)
	}
}

func TestNameIsTheFullNameOfAPathOrALink(t *testing.T) {
	for reference, want := range map[string]string{
		"issue-name": "issue-name", "[[issue-name]]": "issue-name", "#issue-name": "issue-name",
		"issues/open/issue-name.md": "issue-name", `issues\open\web\issue-name.md`: "web/issue-name",
	} {
		if got := Name(reference); got != want {
			t.Errorf("Name(%q) = %q, want %q", reference, got, want)
		}
	}
}

func TestTraceGetsEachReadOnce(t *testing.T) {
	x := NewIndex(tracker(t, map[string]string{"open/fix-login-bug": "state: open"}))
	var reads []string
	x.Trace = func(path string) { reads = append(reads, filepath.Base(path)) }

	issue, _, _ := x.Match("fix-login-bug")
	_, _ = x.Document(issue)
	_, _ = x.Document(issue)
	_, _ = x.Header(issue)

	if !slices.Equal(reads, []string{"fix-login-bug.md"}) {
		t.Errorf("reads = %q", reads)
	}
}

func equalNames(t *testing.T, want []string, files []File) {
	t.Helper()
	var got []string
	for _, f := range files {
		got = append(got, f.Name)
	}
	if !slices.Equal(want, got) {
		t.Errorf("names %q, want %q", got, want)
	}
}
