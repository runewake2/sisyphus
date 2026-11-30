package mergequeue

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/runewake2/sisyphus/internal/hephaestus/repo"
	"github.com/runewake2/sisyphus/internal/hephaestus/scratch"
)

// A line is the new history that a run builds, in a scratch working copy of its own: a jj workspace
// in a jj repo, or a git worktree in a git repo. The files of the working copy follow the tip of
// the line, so the planners and the checks read them there.
type line interface {
	// Dir is the directory of the scratch working copy.
	Dir() string
	// Repo is the scratch working copy as a repo, for the planners.
	Repo() repo.Repo
	// Commits returns the commits of bookmark that the line does not have yet, oldest first: not in
	// the base, and not in one of the done bookmarks.
	Commits(bookmark string, done []string) ([]string, error)
	// HasMerges reports whether one of those commits is a merge commit.
	HasMerges(bookmark string, done []string) (bool, error)
	// Immutable reports whether the VCS refuses to rewrite one of those commits.
	Immutable(bookmark string, done []string) (bool, error)
	// Pick puts one commit onto the line. A conflict gives ok false, with the files of the conflict.
	Pick(commit string) (files []string, ok bool, err error)
	// Settle makes the files of the working copy agree with the tip of the line, and fails if the
	// working copy then has changes: the planners and the checks read the files, and the next commit
	// would take the changes. Call it after Pick, before anything reads the files.
	Settle() error
	// CommitFiles commits the changed files of the working copy, with the message. A commit that
	// changes a path not in files is an *unexpectedFiles error, and stays on the line for Rollback.
	CommitFiles(message string, files []string) error
	// AddedSince returns the files below dir that the line added since the commit since, in the
	// order of the commits that added them.
	AddedSince(since, dir string) ([]string, error)
	// Head returns the commit at the tip of the line.
	Head() (string, error)
	// Rollback puts the line and its working copy back at the commit to, and drops what came after.
	// A rollback that fails is an error: what came after would leak into the repo or the line.
	Rollback(to string) error
	// Land moves the merged bookmarks onto the line, whose tip is head, and returns the final tip.
	Land(moves []move, head string) (landed, error)
	// Bookmark makes the bookmark name at the commit.
	Bookmark(name, commit string) error
	// Close removes the scratch working copy.
	Close()
}

// newLine makes the line of a run, at the base commit.
func newLine(r repo.Repo, baseID string) (line, error) {
	switch r.VCS {
	case repo.JJ:
		return newJJLine(r, baseID)
	case repo.Git:
		return newGitLine(r, baseID)
	}
	return nil, errors.New("The merge queue needs a jj or git repo.")
}

// jjLine builds the line with jj, in a scratch workspace of the repo. Its working-copy commit rides
// the tip: jj duplicate --insert-before @ puts the copy of a commit under it, so the duplicate is
// always @-. The copies are a trial: a bookmark that fails must not change. Land rebases the commits
// of the bookmarks that passed, and drops the copies.
//
// A snapshot records what is on disk, and the disk can be behind @, for example after a checkout
// that failed part of the way: the snapshot then records the missing files as deleted, and the next
// commit deletes them from the bookmark (#version-commit-carries-unrelated-tree). So the queries run
// with --ignore-working-copy, Settle fails on a snapshot with changes, and CommitFiles checks the
// commit that it made. The commands that change @ keep their snapshot: with --ignore-working-copy,
// they make the working copy stale, and jj workspace update-stale snapshots a stale working copy at
// its old operation, which makes a divergent copy of @ with what is on disk.
type jjLine struct {
	root     string // the workspace of the user, where the scratch workspace was added
	dir      string
	name     string
	baseID   string
	startOp  string // the jj operation before the run
	identity []string
}

func newJJLine(r repo.Repo, baseID string) (line, error) {
	dir, err := os.MkdirTemp("", "hephaestus-merge-queue-")
	if err != nil {
		return nil, err
	}
	os.Remove(dir) // jj workspace add makes it
	l := &jjLine{root: r.Root, dir: dir, name: filepath.Base(dir), baseID: baseID, identity: jjIdentity(r.Root)}
	if l.startOp, err = l.jjIn(r.Root, "--ignore-working-copy", "op", "log", "--no-graph", "--limit", "1", "-T", "id.short(12)"); err != nil {
		return nil, err
	}
	if _, err := l.jjIn(r.Root, "workspace", "add", "--name", l.name, "-r", baseID, dir); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *jjLine) Dir() string     { return l.dir }
func (l *jjLine) Repo() repo.Repo { return repo.Repo{Root: l.dir, VCS: repo.JJ} }

// jj runs jj in the scratch workspace, and returns its trimmed stdout.
func (l *jjLine) jj(args ...string) (string, error) {
	return l.jjIn(l.dir, args...)
}

// query runs a jj command that changes nothing, without a snapshot of the working copy.
func (l *jjLine) query(args ...string) (string, error) {
	return l.jjIn(l.dir, append([]string{"--ignore-working-copy"}, args...)...)
}

func (l *jjLine) jjIn(dir string, args ...string) (string, error) {
	return repo.Run(dir, "jj", l.identity, args...)
}

// jjIdentity gives jj an author when the user has none, so that a run never fails for it. A
// configured name and email win. The jj twin of scratch.Identity: two tools are two functions,
// because this one builds jj flags with a jj command. The pairs keep a fixed order: a sort of the
// flat list would put the two --config flags first and break them.
func jjIdentity(dir string) []string {
	fallbacks := [][2]string{{"user.email", "hephaestus@localhost"}, {"user.name", "hephaestus merge queue"}}
	var args []string
	for _, fallback := range fallbacks {
		cmd := exec.Command("jj", "config", "get", fallback[0])
		cmd.Dir = dir
		if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) == "" {
			args = append(args, "--config", fallback[0]+"="+fallback[1])
		}
	}
	return args
}

// newCommits is the revset of the commits of bookmark that the line does not have yet.
func (l *jjLine) newCommits(bookmark string, done []string) string {
	set := fmt.Sprintf("::bookmarks(exact:%s) ~ ::%s", strconv.Quote(bookmark), l.baseID)
	for _, bm := range done {
		set += fmt.Sprintf(" ~ ::bookmarks(exact:%s)", strconv.Quote(bm))
	}
	return set
}

func (l *jjLine) Commits(bookmark string, done []string) ([]string, error) {
	out, err := l.query("log", "--no-graph", "--reversed", "-r", l.newCommits(bookmark, done), "-T", `commit_id ++ "\n"`)
	return repo.Lines(out), err
}

func (l *jjLine) HasMerges(bookmark string, done []string) (bool, error) {
	out, err := l.query("log", "--no-graph", "-r", "("+l.newCommits(bookmark, done)+") & merges()", "-T", `commit_id ++ "\n"`)
	return len(repo.Lines(out)) > 0, err
}

func (l *jjLine) Immutable(bookmark string, done []string) (bool, error) {
	out, err := l.query("log", "--no-graph", "-r", "("+l.newCommits(bookmark, done)+") & immutable()", "-T", `commit_id ++ "\n"`)
	return len(repo.Lines(out)) > 0, err
}

func (l *jjLine) Pick(commit string) ([]string, bool, error) {
	if _, err := l.jj("duplicate", "-r", commit, "--insert-before", "@"); err != nil {
		return nil, false, err
	}
	conflict, err := l.query("log", "--no-graph", "-r", "@-", "-T", `if(conflict, "true", "false")`)
	if err != nil {
		return nil, false, err
	}
	if conflict != "true" {
		return nil, true, nil
	}
	list, _ := l.query("resolve", "--list", "-r", "@-")
	var files []string
	for _, file := range repo.Lines(list) {
		// A line of jj resolve --list is the path, two or more spaces, and what the conflict is.
		if i := strings.Index(file, "  "); i > 0 {
			file = file[:i]
		}
		files = append(files, file)
	}
	return files, false, nil
}

// Settle snapshots the working copy, and the snapshot must find no change: @ is empty on the line,
// so a change is a file that the disk does not have as jj checked it out, or one that another
// program wrote.
func (l *jjLine) Settle() error {
	summary, err := l.jj("diff", "-r", "@", "--summary")
	if err != nil {
		return err
	}
	return settled(summaryPaths(summary))
}

// CommitFiles commits the snapshot of the working copy, then reads what the commit changed: a
// check before the commit would miss what the snapshot of the commit itself records.
func (l *jjLine) CommitFiles(message string, files []string) error {
	if _, err := l.jj("commit", "-m", message); err != nil {
		return err
	}
	summary, err := l.query("diff", "-r", "@-", "--summary")
	if err != nil {
		return err
	}
	return onlyFiles(summaryPaths(summary), files)
}

// summaryPaths returns each path of the output of jj diff --summary: both paths of a rename or a
// copy, "R dir/{old => new}" for example, because the old path is removed or must stay.
func summaryPaths(summary string) []string {
	var paths []string
	for _, line := range repo.Lines(summary) {
		_, change, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		open, arrow, end := strings.Index(change, "{"), strings.Index(change, " => "), strings.Index(change, "}")
		if open < 0 || arrow < open || end < arrow {
			paths = append(paths, change)
			continue
		}
		prefix, suffix := change[:open], change[end+1:]
		for _, part := range []string{change[open+1 : arrow], change[arrow+4 : end]} {
			// "{ => sub}/file" has an empty side: the path then has no directory there.
			paths = append(paths, strings.ReplaceAll(prefix+part+suffix, "//", "/"))
		}
	}
	return paths
}

func (l *jjLine) AddedSince(since, dir string) ([]string, error) {
	commits, err := l.query("log", "--no-graph", "--reversed", "-r", fmt.Sprintf("(%s..@) ~ @", since), "-T", `commit_id ++ "\n"`)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, commit := range repo.Lines(commits) {
		summary, err := l.query("diff", "-r", commit, "--summary")
		if err != nil {
			return nil, err
		}
		for _, change := range repo.Lines(summary) {
			if file, ok := strings.CutPrefix(change, "A "); ok && strings.HasPrefix(file, dir+"/") {
				files = append(files, file)
			}
		}
	}
	return files, nil
}

func (l *jjLine) Head() (string, error) {
	return l.query("log", "--no-graph", "-r", "@-", "-T", "commit_id")
}

// Rollback abandons the commits above to, also the working-copy commit: jj makes a new empty one on
// to, and the files follow. The abandon snapshots the working copy on purpose: what the checks left
// goes into the abandoned commit, and leaves the disk with it. A failed abandon is an error: the
// abandoned commits would stay as visible heads of the repo.
func (l *jjLine) Rollback(to string) error {
	_, err := l.jj("abandon", "-r", to+"..@")
	return err
}

// Land rebases the commits of each bookmark onto the line, in order, with what is on top of them,
// and puts the version commit of the bookmark directly above them. The trees are those of the copies,
// which passed the checks; a difference is an error. An error part of the way leaves some bookmarks
// moved, and its message tells how to undo the run: jj has no transaction over several commands.
func (l *jjLine) Land(moves []move, head string) (landed, error) {
	result := landed{Undo: "jj op restore " + l.startOp}
	versions := map[string]string{}
	for _, m := range moves {
		rev := bookmarkRev(m.Bookmark)
		if now, err := l.query("log", "--no-graph", "-r", rev, "-T", "commit_id"); err != nil {
			return landed{}, err
		} else if now != m.From {
			return landed{}, fmt.Errorf("The bookmark %s moved while the run tried it. No bookmark moved. Run the merge queue again.", m.Bookmark)
		}
		if m.Version != "" {
			// A commit id changes when a commit below it moves; a change id does not.
			id, err := l.query("log", "--no-graph", "-r", m.Version, "-T", "change_id")
			if err != nil {
				return landed{}, err
			}
			versions[m.Bookmark] = id
		}
	}
	fail := func(err error) (landed, error) {
		return result, fmt.Errorf("The rebase of the bookmarks stopped: %v. Run %s to undo the run; it also undoes what others did in the repo since.", err, result.Undo)
	}
	tip := l.baseID
	for _, m := range moves {
		rev := bookmarkRev(m.Bookmark)
		first, err := l.query("log", "--no-graph", "-r", fmt.Sprintf("roots(::%s ~ ::%s)", rev, tip), "-T", "commit_id")
		if err != nil {
			return fail(err)
		}
		if first == "" {
			continue // a bookmark below moved it onto the line already
		}
		if _, err := l.jj("rebase", "-s", first, "-d", tip); err != nil {
			return fail(err)
		}
		top := rev
		if version := versions[m.Bookmark]; version != "" {
			if _, err := l.jj("rebase", "-r", version, "--insert-after", rev); err != nil {
				return fail(err)
			}
			top = version
		}
		if tip, err = l.query("log", "--no-graph", "-r", top, "-T", "commit_id"); err != nil {
			return fail(err)
		}
	}
	if diff, err := l.query("diff", "--from", head, "--to", tip, "--summary"); err != nil {
		return fail(err)
	} else if diff != "" {
		return fail(fmt.Errorf("the rebased line differs from the line that passed the checks:\n%s", diff))
	}
	if err := l.Rollback(l.baseID); err != nil {
		return fail(err)
	}
	result.Head = tip
	return result, nil
}

// bookmarkRev is the revset of one bookmark.
func bookmarkRev(bookmark string) string {
	return fmt.Sprintf("bookmarks(exact:%s)", strconv.Quote(bookmark))
}

func (l *jjLine) Bookmark(name, commit string) error {
	_, err := l.jj("bookmark", "create", name, "-r", commit)
	return err
}

// Close forgets the scratch workspace and abandons its working-copy commit, so that the repo keeps
// no trace of the run but the result. Land can make the workspace of the user stale, and jj refuses
// to read a stale working copy.
func (l *jjLine) Close() {
	wc, err := l.query("log", "--no-graph", "-r", "@", "-T", "commit_id")
	l.jjIn(l.root, "--ignore-working-copy", "workspace", "forget", l.name)
	if err == nil {
		l.jjIn(l.root, "--ignore-working-copy", "abandon", "-r", wc)
	}
	os.RemoveAll(l.dir)
}

// gitLine builds the line with git, in a scratch worktree of the git directory of the repo,
// detached at the base: HEAD is the tip. The worktree comes from package scratch, whose lock per
// git directory keeps a merge-queue run and a referendum reviewer from pruning each other.
type gitLine struct {
	worktree *scratch.Worktree
	baseID   string
	identity []string
}

func newGitLine(r repo.Repo, baseID string) (line, error) {
	gitDir, err := r.GitDir()
	if err != nil {
		return nil, err
	}
	w, err := scratch.New(gitDir, baseID, "hephaestus-merge-queue-")
	if err != nil {
		return nil, err
	}
	return &gitLine{worktree: w, baseID: baseID, identity: scratch.Identity(w.Dir, "hephaestus merge queue")}, nil
}

func (l *gitLine) Dir() string     { return l.worktree.Dir }
func (l *gitLine) Repo() repo.Repo { return repo.Repo{Root: l.worktree.Dir, VCS: repo.Git} }

// git runs git in the worktree, and returns its trimmed stdout.
func (l *gitLine) git(args ...string) (string, error) {
	return repo.Run(l.worktree.Dir, "git", l.identity, args...)
}

// gitDirCmd runs git on the git directory, outside the worktree.
func (l *gitLine) gitDirCmd(args ...string) (string, error) {
	return repo.Run("", "git", []string{"--git-dir=" + l.worktree.GitDir}, args...)
}

// newCommits is the rev-list arguments of the commits of bookmark that the line does not have yet.
func (l *gitLine) newCommits(bookmark string, done []string) []string {
	args := []string{bookmark, "^" + l.baseID}
	for _, bm := range done {
		args = append(args, "^"+bm)
	}
	return args
}

func (l *gitLine) Commits(bookmark string, done []string) ([]string, error) {
	out, err := l.git(append([]string{"rev-list", "--reverse", "--topo-order"}, l.newCommits(bookmark, done)...)...)
	return repo.Lines(out), err
}

func (l *gitLine) HasMerges(bookmark string, done []string) (bool, error) {
	out, err := l.git(append([]string{"rev-list", "--merges"}, l.newCommits(bookmark, done)...)...)
	return len(repo.Lines(out)) > 0, err
}

func (l *gitLine) Immutable(string, []string) (bool, error) { return false, nil }

func (l *gitLine) Pick(commit string) ([]string, bool, error) {
	if _, err := l.git("cherry-pick", "--allow-empty", "--keep-redundant-commits", commit); err != nil {
		files, _ := l.git("diff", "--name-only", "--diff-filter=U")
		return repo.Lines(files), false, nil
	}
	return nil, true, nil
}

// Settle has nothing to check out: git writes the files when it picks. The worktree must be clean.
func (l *gitLine) Settle() error {
	status, err := l.git("status", "--porcelain", "--untracked-files=all", "--no-renames")
	if err != nil {
		return err
	}
	var paths []string
	for _, line := range repo.Lines(status) {
		if len(line) > 3 {
			paths = append(paths, line[3:])
		}
	}
	return settled(paths)
}

func (l *gitLine) CommitFiles(message string, files []string) error {
	if _, err := l.git("add", "-A"); err != nil {
		return err
	}
	if _, err := l.git("commit", "--quiet", "-m", message); err != nil {
		return err
	}
	changed, err := l.git("diff-tree", "--no-commit-id", "--name-only", "-r", "--no-renames", "HEAD")
	if err != nil {
		return err
	}
	return onlyFiles(repo.Lines(changed), files)
}

func (l *gitLine) AddedSince(since, dir string) ([]string, error) {
	out, err := l.git("log", "--reverse", "--diff-filter=A", "--name-only", "--format=", since+"..HEAD", "--", dir)
	return repo.Lines(out), err
}

func (l *gitLine) Head() (string, error) {
	return l.git("rev-parse", "HEAD")
}

func (l *gitLine) Rollback(to string) error {
	l.git("cherry-pick", "--abort") // there may be no cherry-pick to abort
	if _, err := l.git("reset", "--quiet", "--hard", to); err != nil {
		return err
	}
	_, err := l.git("clean", "-fdq")
	return err
}

// Land points each branch at the copy of its commit on the line: the cherry-picks are the rebase, so
// the line does not change. A branch that cannot move stays, with a warning: the line has its work.
func (l *gitLine) Land(moves []move, head string) (landed, error) {
	result := landed{Head: head}
	var undo []string
	for _, m := range moves {
		if now, _ := l.git("rev-parse", "--verify", "--quiet", "refs/heads/"+m.Bookmark); now != m.From {
			result.Warnings = append(result.Warnings, fmt.Sprintf("The bookmark %s does not move: it moved while the run tried it", m.Bookmark))
			continue
		}
		// git branch -f refuses a branch that a worktree has checked out.
		if _, err := l.gitDirCmd("branch", "-f", m.Bookmark, m.To); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("The bookmark %s does not move: %v", m.Bookmark, err))
			continue
		}
		undo = append(undo, fmt.Sprintf("git branch -f %s %s", m.Bookmark, m.From))
	}
	result.Undo = strings.Join(undo, " && ")
	return result, nil
}

func (l *gitLine) Bookmark(name, commit string) error {
	_, err := l.gitDirCmd("branch", name, commit)
	return err
}

func (l *gitLine) Close() {
	l.worktree.Remove()
	os.RemoveAll(l.worktree.Dir)
}

// settled is the result of Settle: an error that lists the changed paths of the working copy, if
// there are some.
func settled(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	return fmt.Errorf("The scratch working copy has changes that no commit of the line has, so its files do not agree with the line: %s. The disk is behind the VCS, or another program changed the files. No bookmark moved. Run the merge queue again.", strings.Join(paths, ", "))
}

// unexpectedFiles is a version commit that changes paths that the version step did not write.
type unexpectedFiles struct {
	paths []string
}

func (e *unexpectedFiles) Error() string {
	return "the version commit changes files that the version step did not write: " + strings.Join(e.paths, ", ")
}

// onlyFiles returns an *unexpectedFiles error if changed has a path that is not in files.
func onlyFiles(changed, files []string) error {
	var unexpected []string
	for _, file := range changed {
		if !slices.Contains(files, file) && !slices.Contains(unexpected, file) {
			unexpected = append(unexpected, file)
		}
	}
	if len(unexpected) > 0 {
		return &unexpectedFiles{paths: unexpected}
	}
	return nil
}
