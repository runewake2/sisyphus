package tracker

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func run(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

func commit(t *testing.T, repo, when, message string) {
	t.Helper()
	env := []string{"GIT_AUTHOR_DATE=" + when, "GIT_COMMITTER_DATE=" + when}
	run(t, repo, nil, "git", "add", "-A")
	run(t, repo, env, "git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", message)
}

func move(t *testing.T, repo, from, to string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, to)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(repo, from), filepath.Join(repo, to)); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryFindsTheFirstMoveToInProgress(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	repo := t.TempDir()
	run(t, repo, nil, "git", "init", "-q", "-b", "main")
	issues := filepath.Join(repo, "issues")
	body := "Some body text that stays the same, so that git finds the rename.\n"
	write(t, issues, "open/fix-it.md", "title: Fix it\ncreated: 2026-10-01", body)
	write(t, issues, "open/p/later.md", "title: Later\ncreated: 2026-10-01", body+"later\n")
	write(t, issues, "open/p/reused.md", "title: Reused\ncreated: 2026-10-20", body+"reused\n")
	commit(t, repo, "2026-10-01T10:00:00Z", "file")

	move(t, issues, "open/fix-it.md", "in-progress/fix-it.md")
	commit(t, repo, "2026-10-02T10:00:00Z", "start fix-it")
	// The tracker moves to project directories; the issue keeps its first start.
	move(t, issues, "in-progress/fix-it.md", "in-progress/p/fix-it.md")
	commit(t, repo, "2026-10-05T10:00:00Z", "move to projects")
	move(t, issues, "in-progress/p/fix-it.md", "closed/p/fix-it.md")
	move(t, issues, "open/p/later.md", "in-progress/p/later.md")
	commit(t, repo, "2026-10-07T10:00:00Z", "close fix-it, start later")
	// A start before the creation date belongs to an older issue with the same name.
	if err := os.MkdirAll(filepath.Join(issues, "in-progress", "p"), 0o755); err != nil {
		t.Fatal(err)
	}
	move(t, issues, "open/p/reused.md", "in-progress/p/reused.md")
	commit(t, repo, "2026-10-08T10:00:00Z", "start reused early")

	ref := HistoryRef(issues)
	if ref == "" {
		t.Fatal("no ref")
	}
	h, err := ReadHistory(issues, ref)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := Load(issues)
	if err != nil {
		t.Fatal(err)
	}
	tr.ApplyHistory(h)
	var got []string
	for _, e := range tr.Events {
		if e.Issue == "p/fix-it" {
			got = append(got, fmt.Sprintf("%s %s>%s %s", e.Kind, e.From, e.To, e.Time[:10]))
		}
	}
	want := []string{
		"state in-progress>closed 2026-10-07",
		"moved in-progress>in-progress 2026-10-05",
		"state open>in-progress 2026-10-02",
		"created >open 2026-10-01",
	}
	if !slices.Equal(got, want) {
		t.Errorf("events of p/fix-it:\n got %q\nwant %q", got, want)
	}
	if c := tr.Issue("p/fix-it").Changed; c != "2026-10-07T10:00:00Z" {
		t.Errorf("changed %q", c)
	}
	for _, e := range tr.Events {
		if e.Issue == "p/reused" && e.Kind == EventState {
			t.Errorf("an event from before the creation date was kept: %+v", e)
		}
	}
	for name, want := range map[string]string{
		"p/fix-it": "2026-10-02T10:00:00Z",
		"p/later":  "2026-10-07T10:00:00Z",
		"p/reused": "",
	} {
		if got := tr.Issue(name).Started; got != want {
			t.Errorf("%s started %q, want %q", name, got, want)
		}
	}
}

func TestHistoryOutsideGitIsEmpty(t *testing.T) {
	dir := t.TempDir()
	if ref := HistoryRef(dir); ref != "" {
		t.Skipf("the temp dir is inside a git repo at %s", ref)
	}
	h, err := ReadHistory(dir, "")
	if err != nil || len(h.events) != 0 {
		t.Errorf("got %v, %v", h, err)
	}
}

func TestCreatorIsRead(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/p/one.md", "title: One\ncreator: corp-1d", "")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := tr.Issue("one").Creator; got != "corp-1d" {
		t.Errorf("creator %q", got)
	}
}

func TestParseHistoryJoinsADeleteAndAnAdd(t *testing.T) {
	out := []byte("C abc1234\t2026-11-01T10:00:00Z\tissues: update fix-it\n\n" +
		"D\tissues/open/p/fix-it.md\n" +
		"A\tissues/in-progress/p/fix-it.md\n" +
		"M\tissues/open/p/other.md\n" +
		"M\tissues/TEMPLATE.md\n")
	var got []string
	for _, e := range parseHistory(out, "issues") {
		got = append(got, fmt.Sprintf("%s %s %s>%s %s %s", e.name, e.Kind, e.From, e.To, e.Commit, e.Subject))
	}
	want := []string{
		"p/fix-it state open>in-progress abc1234 issues: update fix-it",
		"p/other edited open> abc1234 issues: update fix-it",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
