package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

func TestLintPassesACleanRepo(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "auth-epic-test")
	r.mustRun("new", "login-sub-test", "--parent", "auth-epic-test", "--tags", "bug")
	r.write("design/notes.md", "See [[login-sub-test]] and [[widget-scheduler#Status API]].\n")

	res := r.run("lint")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	contains(t, res.output, "2 issues and ")
	contains(t, res.output, "Markdown files: no problems.")
}

// replaceIn edits a file of the test repo by hand, the way a person would.
func (r *testRepo) replaceIn(relative, old, replacement string) {
	r.t.Helper()
	content := r.read(relative)
	if !strings.Contains(content, old) {
		r.t.Fatalf("%s does not contain %q", relative, old)
	}
	r.write(relative, strings.Replace(content, old, replacement, 1))
}

func TestLintReportsEachKindOfProblem(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.mustRun("new", "second-issue-test", "--depends-on", "first-issue-test", "--parent", "first-issue-test")
	r.mustRun("new", "loose-issue-test")

	// Hand edits that the commands would refuse.
	r.write("issues/open/no-frontmatter-test.md", "# No frontmatter\n")
	r.replaceIn("issues/open/loose-issue-test.md", "priority: medium", "priority: urgent")
	r.replaceIn("issues/open/loose-issue-test.md", "tags: []", "tags: [needs review]")
	r.replaceIn("issues/open/loose-issue-test.md", "title: \"Loose issue test\"", "title: [broken")
	r.replaceIn("issues/open/loose-issue-test.md", "remote:", "remote: x\n  - stray line")
	r.replaceIn("issues/open/first-issue-test.md", "parent:", `parent: "[[second-issue-test]]"`)
	r.replaceIn("issues/open/first-issue-test.md", "depends-on: []", `depends-on: ["[[second-issue-test]]", "[[gone-issue-test]]"]`)
	r.write("issues/closed/loose-issue-test.md", strings.Replace(r.read("issues/open/loose-issue-test.md"), "state: open", "state: closed", 1))
	r.write("design/notes.md", "# Notes\n\nSee [[nowhere-at-all]] and [[widget-scheduler#No Such Heading]].\n\n| Doc |\n|---|\n| [[README|the readme]] |\n")

	res := r.run("lint")

	equal(t, 1, res.exit)
	for _, want := range []string{
		"issues/open/no-frontmatter-test.md: the file cannot be read",
		"issues/open/loose-issue-test.md: its priority 'urgent' is not one of",
		"issues/open/loose-issue-test.md: the tag 'needs review' has a space",
		"issues/open/loose-issue-test.md: the value of 'title' opens a list",
		`issues/open/loose-issue-test.md: the frontmatter line "  - stray line`,
		"issues/open/loose-issue-test.md: the issue 'loose-issue-test' is in more than one state directory: issues/open/loose-issue-test.md, issues/closed/loose-issue-test.md",
		"issues/open/first-issue-test.md: its parent chain is a cycle: first-issue-test → second-issue-test → first-issue-test",
		"issues/open/first-issue-test.md: its depends-on entry 'gone-issue-test' does not exist",
		"issues/open/first-issue-test.md: its dependencies form a cycle: first-issue-test → second-issue-test → first-issue-test",
		"design/notes.md:3: the link [[nowhere-at-all]] is missing",
		"design/notes.md:3: the link [[widget-scheduler#No Such Heading]] is missing-heading",
		"design/notes.md:7: the link [[README|the readme]] is in a table and has an alias: Markdown reads its | as the end of the cell. Remove the alias",
	} {
		contains(t, res.output, want)
	}
	contains(t, res.error, "problems in")
	isTrue(t, !strings.Contains(res.output, "second-issue-test.md: its parent chain"), "a cycle is reported once")
	isTrue(t, !strings.Contains(res.output, "second-issue-test.md: its dependencies form"), "a cycle is reported once")
}

func TestLintReportsALongerDependencyCycleOnceInOrder(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "cycle-c-test")
	r.mustRun("new", "cycle-b-test", "--depends-on", "cycle-c-test")
	r.mustRun("new", "cycle-a-test", "--depends-on", "cycle-b-test")
	r.mustRun("new", "outside-issue-test", "--depends-on", "cycle-a-test")
	r.replaceIn("issues/open/cycle-c-test.md", "depends-on: []", `depends-on: ["[[cycle-a-test]]"]`)

	res := r.run("lint")

	equal(t, 1, res.exit)
	equal(t, 1, strings.Count(res.output, "form a cycle"))
	contains(t, res.output, "issues/open/cycle-a-test.md: its dependencies form a cycle: cycle-a-test → cycle-b-test → cycle-c-test → cycle-a-test")
}

func TestLintReportsAParentThatDoesNotExistAndADependencyOnItself(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "lonely-issue-test")
	r.replaceIn("issues/open/lonely-issue-test.md", "parent:", `parent: "[[gone-epic-test]]"`)
	r.replaceIn("issues/open/lonely-issue-test.md", "depends-on: []", `depends-on: ["[[lonely-issue-test]]"]`)

	res := r.run("lint")

	contains(t, res.output, "issues/open/lonely-issue-test.md: its parent [[gone-epic-test]] does not exist")
	contains(t, res.output, "issues/open/lonely-issue-test.md: it depends on itself")
}

func TestLintWritesNothing(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.replaceIn("issues/open/first-issue-test.md", "state: open", "state: closed")
	before := snapshotFiles(t, r.root)

	r.run("lint")

	equal(t, before, snapshotFiles(t, r.root))
}

func TestLintPrintsJSON(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.replaceIn("issues/open/first-issue-test.md", "effort: medium", "effort: huge")

	res := r.run("lint", "--json")

	equal(t, 1, res.exit)
	var result lintResult
	if err := json.Unmarshal([]byte(res.output), &result); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, res.output)
	}
	equal(t, 1, result.Issues)
	equal(t, 1, len(result.Problems))
	equal(t, "issues/open/first-issue-test.md", result.Problems[0].File)
	contains(t, result.Problems[0].Problem, "its effort 'huge'")
}

// snapshotFiles returns every file below root with its content, as one string, so that a test can
// see any change.
func snapshotFiles(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		b.WriteString(path + "\n" + string(content) + "\n")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestLintReadsEachIssueFileOnce(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.mustRun("new", "second-issue-test", "--depends-on", "first-issue-test")

	reads := readsOf(r, "lint")

	equal(t, 1, reads["issues/open/first-issue-test.md"])
	equal(t, 1, reads["issues/open/second-issue-test.md"])
	equal(t, 1, reads["README.md"])
}

func TestLintGivesTheRightLineForALinkInAnIssue(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.mustRun("edit", "first-issue-test", "Notes", "See [[nowhere-at-all]].")
	r.write("issues/open/crlf-issue-test.md", markdown.UTF8BOM+strings.ReplaceAll(r.read("issues/open/first-issue-test.md"), "\n", "\r\n"))
	line := 0
	for i, l := range strings.Split(r.read("issues/open/first-issue-test.md"), "\n") {
		if strings.Contains(l, "[[nowhere-at-all]]") {
			line = i + 1
		}
	}

	res := r.run("lint")

	contains(t, res.output, fmt.Sprintf("issues/open/first-issue-test.md:%d: the link [[nowhere-at-all]] is missing", line))
	contains(t, res.output, fmt.Sprintf("issues/open/crlf-issue-test.md:%d: the link [[nowhere-at-all]] is missing", line))
}

// brokenLintRepo has a problem in two issues and in one other document.
func brokenLintRepo(t *testing.T) *testRepo {
	t.Helper()
	r := newTestRepo(t)
	r.mustRun("new", "good-issue-test")
	r.mustRun("new", "bad-issue-test")
	r.mustRun("new", "other-bad-test")
	r.replaceIn("issues/open/bad-issue-test.md", "priority: medium", "priority: urgent")
	r.replaceIn("issues/open/other-bad-test.md", "priority: medium", "priority: urgent")
	r.write("design/notes.md", "See [[nowhere-at-all]].\n")
	return r
}

func TestLintPathsReportOnlyTheSelectedFiles(t *testing.T) {
	r := brokenLintRepo(t)

	res := r.run("lint", "bad-issue-test", r.pathOf("design/notes.md"))

	equal(t, 1, res.exit)
	contains(t, res.output, "issues/open/bad-issue-test.md: its priority 'urgent'")
	contains(t, res.output, "design/notes.md:1: the link [[nowhere-at-all]] is missing")
	isTrue(t, !strings.Contains(res.output, "other-bad-test"), "a file that is not selected has no problems in the output")
	contains(t, res.error, "2 problems in 1 issue and 2 Markdown files selected of 3 issues and ")
}

func TestLintPathsPassWhenOnlyOtherFilesHaveProblems(t *testing.T) {
	r := brokenLintRepo(t)

	res := r.run("lint", "good-issue-test")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	contains(t, res.output, "1 issue and 1 Markdown file selected of 3 issues and ")
	contains(t, res.output, "Markdown files in the repo: no problems.")
}

func TestLintPathsSelectADirectoryRelativeToTheRoot(t *testing.T) {
	r := brokenLintRepo(t)

	res := r.run("lint", "design")

	equal(t, 1, res.exit)
	contains(t, res.output, "design/notes.md:1: the link [[nowhere-at-all]] is missing")
	isTrue(t, !strings.Contains(res.output, "bad-issue-test"), "the issues are not in design/")
}

func TestLintPathsRefuseAPathThatMatchesNothing(t *testing.T) {
	r := brokenLintRepo(t)

	res := r.run("lint", "no-such-thing-test")

	equal(t, 1, res.exit)
	contains(t, res.error, "No file, directory, or issue matches 'no-such-thing-test'.")
}

func TestLintPathsReportACycleThroughASelectedIssue(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "alpha-issue-test")
	r.mustRun("new", "beta-issue-test", "--depends-on", "alpha-issue-test")
	r.replaceIn("issues/open/alpha-issue-test.md", "depends-on: []", `depends-on: ["[[beta-issue-test]]"]`)

	res := r.run("lint", "beta-issue-test")

	equal(t, 1, res.exit)
	contains(t, res.output, "issues/open/beta-issue-test.md: its dependencies form a cycle: alpha-issue-test → beta-issue-test → alpha-issue-test")
	isTrue(t, !strings.Contains(res.output, "alpha-issue-test.md:"), "the cycle is reported on the selected file only")
}

func TestLintJSONOfSelectedFilesHasTheRepoCounts(t *testing.T) {
	r := brokenLintRepo(t)

	res := r.run("lint", "--json", "bad-issue-test")

	var got lintResult
	if err := json.Unmarshal([]byte(res.output), &got); err != nil {
		t.Fatal(err)
	}
	equal(t, true, got.Selected)
	equal(t, 1, got.Issues)
	equal(t, 3, got.RepoIssues)
	equal(t, 1, len(got.Problems))
}

func TestLintChangedSinceInGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	r := brokenLintRepo(t)
	r.git("init", "-q")
	r.git("add", ".")
	r.git("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "base")
	r.git("tag", "base")
	r.replaceIn("issues/open/good-issue-test.md", "priority: medium", "priority: urgent")
	r.write("design/new-notes.md", "See [[also-nowhere]].\n")

	res := r.run("lint", "--changed-since", "base")

	equal(t, 1, res.exit)
	contains(t, res.output, "issues/open/good-issue-test.md: its priority 'urgent'")
	contains(t, res.output, "design/new-notes.md:1: the link [[also-nowhere]] is missing")
	isTrue(t, !strings.Contains(res.output, "bad-issue-test"), "a file that did not change is not reported")
	contains(t, res.error, "2 problems in 1 issue and 2 Markdown files selected of ")
}

func TestLintChangedSinceInJJ(t *testing.T) {
	if _, err := exec.LookPath("jj"); err != nil {
		t.Skip("jj is not installed")
	}
	config := filepath.Join(t.TempDir(), "jj.toml")
	if err := os.WriteFile(config, []byte("user.name = \"Test\"\nuser.email = \"test@example.com\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JJ_CONFIG", config)
	r := brokenLintRepo(t)
	jj := func(args ...string) {
		t.Helper()
		cmd := exec.Command("jj", args...)
		cmd.Dir = r.root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("jj %v failed: %s\n%s", args, err, output)
		}
	}
	jj("git", "init")
	jj("commit", "-m", "base")
	jj("bookmark", "create", "base", "-r", "@-")
	r.replaceIn("issues/open/good-issue-test.md", "priority: medium", "priority: urgent")

	res := r.run("lint", "--changed-since", "base")

	equal(t, 1, res.exit)
	contains(t, res.output, "issues/open/good-issue-test.md: its priority 'urgent'")
	isTrue(t, !strings.Contains(res.output, "bad-issue-test"), "a file that did not change is not reported")
	isTrue(t, !strings.Contains(res.output, "design/notes.md"), "a file that did not change is not reported")
}

func TestLintChangedSinceNeedsARepo(t *testing.T) {
	r := brokenLintRepo(t)

	res := r.run("lint", "--changed-since", "main")

	equal(t, 1, res.exit)
	contains(t, res.error, "--changed-since needs a jj or git repo")
}
