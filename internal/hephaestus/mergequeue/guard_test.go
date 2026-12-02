package mergequeue

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/runewake2/sisyphus/internal/hephaestus/mergeorder"
	"github.com/runewake2/sisyphus/internal/hephaestus/repo"
)

// The tests of #version-commit-carries-unrelated-tree: a version commit must change only the files
// that the version step wrote, also when the disk of the scratch working copy is not what the VCS
// expects.

// versionRepo is a repo at version 0.0.5 with keep.txt on main, and a bookmark for each name. Each
// bookmark adds <name>.txt and an unreleased entry.
type versionRepo struct {
	t    *testing.T
	repo repo.Repo
}

func newVersionRepo(t *testing.T, vcs repo.VCS, bookmarks ...string) *versionRepo {
	t.Helper()
	return newVersionRepoWith(t, vcs, nil, bookmarks...)
}

// newVersionRepoWith is newVersionRepo, and setup adds to the files of main before its commit.
func newVersionRepoWith(t *testing.T, vcs repo.VCS, setup func(*versionRepo), bookmarks ...string) *versionRepo {
	t.Helper()
	if vcs == repo.JJ {
		if _, err := exec.LookPath("jj"); err != nil {
			t.Skip("jj is not installed")
		}
	}
	dir := t.TempDir()
	r := &versionRepo{t: t, repo: repo.Repo{Root: dir, VCS: vcs}}
	r.git("init", "-q", "-b", "main")
	r.write("VERSION", "0.0.5\n")
	r.write("CHANGELOG.md", "# Changelog\n\n## [[0.0.5]] - 2026-10-01\n- Older.\n")
	r.write("changelog/0.0.5.md", "# 0.0.5\n")
	r.write("keep.txt", "keep\n")
	if setup != nil {
		setup(r)
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "base")
	if vcs == repo.JJ {
		r.jj("git", "init", "--colocate")
	}
	for _, name := range bookmarks {
		if vcs == repo.JJ {
			r.jj("new", "main")
		} else {
			r.git("checkout", "-q", "-b", name, "main")
		}
		r.write(name+".txt", name+"\n")
		r.write("changelog/unreleased/unreleased-"+name+".md", "# Unreleased: "+name+"\n\n- Date: 2026-10-09\n- Bookmark: "+name+"\n- Components: cli\n- Changelog: "+name+".\n")
		if vcs == repo.JJ {
			r.jj("describe", "-m", name)
			r.jj("bookmark", "create", name, "-r", "@")
		} else {
			r.git("add", "-A")
			r.git("commit", "-q", "-m", name)
		}
	}
	if vcs == repo.JJ {
		r.jj("new", "main")
	} else {
		r.git("checkout", "-q", "main")
	}
	return r
}

func (r *versionRepo) write(file, content string) {
	r.t.Helper()
	path := filepath.Join(r.repo.Root, file)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *versionRepo) git(args ...string) string {
	r.t.Helper()
	return r.cmd("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)...)
}

func (r *versionRepo) jj(args ...string) string {
	r.t.Helper()
	return r.cmd("jj", append([]string{"--config", "user.name=test", "--config", "user.email=test@example.com"}, args...)...)
}

func (r *versionRepo) cmd(name string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = r.repo.Root
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// options are the options of a run that merges the bookmarks, one task for each.
func (r *versionRepo) options(bookmarks ...string) Options {
	o := Options{Repo: r.repo, Base: "main", Name: "mq/test", Now: time.Now, Out: io.Discard}
	for _, bm := range bookmarks {
		o.Tasks = append(o.Tasks, mergeorder.Task{Name: bm + "-task", State: "closed", Bookmark: bm})
	}
	return o
}

// runWith runs the merge queue on the line that wrap makes from the real line.
func (r *versionRepo) runWith(o Options, wrap func(line) line) (Report, error) {
	r.t.Helper()
	baseID, err := r.repo.CommitOf("main")
	if err != nil {
		r.t.Fatal(err)
	}
	real, err := newLine(r.repo, baseID)
	if err != nil {
		r.t.Fatal(err)
	}
	defer real.Close()
	start := Report{BaseID: baseID, Head: baseID, Base: o.Base, Name: o.Name, Merged: []Merged{}, LeftOut: []LeftOut{}, Warnings: []string{}}
	return run(context.Background(), o, wrap(real), start)
}

// touchers returns the commits outside main that change file.
func (r *versionRepo) touchers(file string) string {
	r.t.Helper()
	if r.repo.VCS == repo.JJ {
		return r.jj("--ignore-working-copy", "log", "--no-graph", "-r", `files("`+file+`") ~ ::main`, "-T", `commit_id ++ "\n"`)
	}
	return r.git("log", "--all", "--format=%H", "^main", "--", file)
}

// afterPick changes the disk of the scratch working copy after each pick.
type afterPick struct {
	line
	change func(dir string)
}

func (l *afterPick) Pick(commit string) ([]string, bool, error) {
	files, ok, err := l.line.Pick(commit)
	if err == nil && ok {
		l.change(l.Dir())
	}
	return files, ok, err
}

// afterSettle changes the disk of the scratch working copy after each Settle, so that the version
// commit is the first command that can see the change.
type afterSettle struct {
	line
	change func(dir string)
}

func (l *afterSettle) Settle() error {
	err := l.line.Settle()
	if err == nil {
		l.change(l.Dir())
	}
	return err
}

func remove(file string) func(string) {
	return func(dir string) { os.Remove(filepath.Join(dir, file)) }
}

func TestAFileMissingOnDiskAfterAPickIsInNoCommit(t *testing.T) {
	r := newVersionRepo(t, repo.JJ, "work")
	report, err := r.runWith(r.options("work"), func(l line) line { return &afterPick{line: l, change: remove("keep.txt")} })
	if err == nil || !strings.Contains(err.Error(), "keep.txt") {
		t.Fatalf("the run does not stop with an error that names keep.txt: %v", err)
	}
	if report.Created {
		t.Fatal("a failed run created the line")
	}
	if touched := r.touchers("keep.txt"); touched != "" {
		t.Fatalf("a commit deletes keep.txt: %s", touched)
	}
}

func TestAChangeOnDiskBeforeTheVersionStepStopsTheRun(t *testing.T) {
	for _, vcs := range []repo.VCS{repo.JJ, repo.Git} {
		t.Run(string(vcs), func(t *testing.T) {
			r := newVersionRepo(t, vcs, "work")
			junk := func(dir string) { os.WriteFile(filepath.Join(dir, "junk.txt"), []byte("junk\n"), 0o644) }
			report, err := r.runWith(r.options("work"), func(l line) line { return &afterPick{line: l, change: junk} })
			if err == nil || !strings.Contains(err.Error(), "junk.txt") {
				t.Fatalf("the run does not stop with an error that names junk.txt: %v", err)
			}
			if report.Created {
				t.Fatal("a failed run created the line")
			}
			if touched := r.touchers("junk.txt"); touched != "" {
				t.Fatalf("a commit has junk.txt: %s", touched)
			}
		})
	}
}

func TestAVersionCommitWithAnUnexpectedFileLeavesTheBookmarkOut(t *testing.T) {
	for _, vcs := range []repo.VCS{repo.JJ, repo.Git} {
		t.Run(string(vcs), func(t *testing.T) {
			r := newVersionRepo(t, vcs, "work")
			before, err := r.repo.CommitOf("work")
			if err != nil {
				t.Fatal(err)
			}
			report, err := r.runWith(r.options("work"), func(l line) line { return &afterSettle{line: l, change: remove("keep.txt")} })
			if err != nil {
				t.Fatal(err)
			}
			if len(report.LeftOut) != 1 || report.LeftOut[0].Reason != "versions" || !slices.Equal(report.LeftOut[0].Files, []string{"keep.txt"}) {
				t.Fatalf("the bookmark is not left out for keep.txt: %+v", report.LeftOut)
			}
			if report.Created || len(report.Merged) != 0 {
				t.Fatalf("the run merged the bookmark: %+v", report)
			}
			if after, _ := r.repo.CommitOf("work"); after != before {
				t.Fatalf("the bookmark moved from %s to %s", before, after)
			}
			if touched := r.touchers("keep.txt"); touched != "" {
				t.Fatalf("a commit deletes keep.txt: %s", touched)
			}
		})
	}
}

func TestWhatTheChecksLeaveIsInNoVersionCommit(t *testing.T) {
	for _, vcs := range []repo.VCS{repo.JJ, repo.Git} {
		t.Run(string(vcs), func(t *testing.T) {
			r := newVersionRepo(t, vcs, "first", "second")
			o := r.options("first", "second")
			o.Checks = "echo debris > debris.txt"
			report, err := Run(context.Background(), o)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Merged) != 2 {
				t.Fatalf("the run did not merge both bookmarks: %+v", report.LeftOut)
			}
			if touched := r.touchers("debris.txt"); touched != "" {
				t.Fatalf("a commit has the file that the checks left: %s", touched)
			}
		})
	}
}
