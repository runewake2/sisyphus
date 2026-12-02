package mergequeue

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/runewake2/sisyphus/internal/hephaestus/repo"
)

// buildSisyphusOnce builds the sisyphus command of this repo, once, and puts it first on PATH: the
// merge queue closes an issue with the sisyphus command.
var buildSisyphusOnce = sync.OnceValue(func() error {
	dir, err := os.MkdirTemp("", "mergequeue-test-bin")
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "sisyphus"), "./cmd/sisyphus")
	cmd.Dir = filepath.Join("..", "..", "..") // the root of the module
	if out, err := cmd.CombinedOutput(); err != nil {
		return &exec.Error{Name: "go build: " + string(out), Err: err}
	}
	return os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
})

// lineFiles returns the files below dir on the commit rev.
func (r *versionRepo) lineFiles(rev, dir string) []string {
	r.t.Helper()
	if r.repo.VCS == repo.JJ {
		return strings.Split(r.jj("--ignore-working-copy", "file", "list", "-r", rev, dir), "\n")
	}
	return strings.Split(r.git("ls-tree", "-r", "--name-only", rev, dir), "\n")
}

func TestTheRunClosesAnIssueInTheVersionCommitOfItsBookmark(t *testing.T) {
	if err := buildSisyphusOnce(); err != nil {
		t.Fatal(err)
	}
	for _, vcs := range []repo.VCS{repo.JJ, repo.Git} {
		t.Run(string(vcs), func(t *testing.T) {
			r := newVersionRepoWith(t, vcs, func(r *versionRepo) {
				r.cmd("sisyphus", "init")
				r.cmd("sisyphus", "new", "work-task")
			}, "work")
			o := r.options("work")
			o.Tasks[0].State = "in-progress"

			report, err := Run(context.Background(), o)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Merged) != 1 || !slices.Equal(report.Merged[0].Closed, []string{"work-task"}) {
				t.Fatalf("the run did not close work-task: %+v %+v", report.Merged, report.Warnings)
			}
			files := r.lineFiles("mq/test", "issues")
			if !slices.Contains(files, "issues/closed/work-task.md") || slices.Contains(files, "issues/open/work-task.md") {
				t.Fatalf("the line does not have the closed issue: %q", files)
			}
			// One commit gives the versions and closes the issue, right after the work.
			var message string
			if vcs == repo.JJ {
				message = r.jj("--ignore-working-copy", "log", "--no-graph", "-r", "mq/test", "-T", "description")
			} else {
				message = r.git("log", "-1", "--format=%B", "mq/test")
			}
			if !strings.HasPrefix(message, "merge-queue: give versions to work") || !strings.Contains(message, "- work-task is closed") {
				t.Fatalf("the version commit does not close the issue:\n%s", message)
			}
		})
	}
}

func TestAnIssueThatTheLineDoesNotHaveIsAWarning(t *testing.T) {
	if err := buildSisyphusOnce(); err != nil {
		t.Fatal(err)
	}
	r := newVersionRepoWith(t, repo.Git, func(r *versionRepo) { r.cmd("sisyphus", "init") }, "work")
	o := r.options("work")
	o.Tasks[0].State = "in-progress"

	report, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Merged) != 1 || len(report.Merged[0].Closed) != 0 {
		t.Fatalf("the work must merge without a close: %+v", report)
	}
	if len(report.Warnings) != 1 || !strings.Contains(report.Warnings[0], "the line has no issue work-task to close") {
		t.Fatalf("want a warning about work-task, got %q", report.Warnings)
	}
}
