package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/runewake2/sisyphus/internal/issues"
	"github.com/runewake2/sisyphus/internal/wikilink"
)

// lintScope is the part of the repo that sisyphus lint reports on. The zero value is the whole repo.
type lintScope struct {
	// paths are the arguments of lint: files, directories, or issue names.
	paths []string
	// changedSince is a revision: lint the Markdown files that changed since it.
	changedSince string
}

func (s lintScope) whole() bool {
	return len(s.paths) == 0 && s.changedSince == ""
}

// selectFiles returns the Markdown files of scope as paths relative to root. Each path argument is a
// file or a directory, relative to the working directory or else to root, or else an issue name.
func selectFiles(root string, scope lintScope, candidates *wikilink.Set, x *issues.Index) (map[string]bool, error) {
	markdownFiles := map[string]bool{}
	for _, c := range candidates.All() {
		if hasSuffixFold(c.Relative, ".md") && !outside(c.Relative) {
			markdownFiles[c.Relative] = true
		}
	}
	selected := map[string]bool{}
	for _, arg := range scope.paths {
		files, err := selectPath(root, arg, markdownFiles, x)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			selected[file] = true
		}
	}
	if scope.changedSince != "" {
		changed, err := changedFiles(root, scope.changedSince)
		if err != nil {
			return nil, err
		}
		for _, file := range changed {
			if markdownFiles[file] {
				selected[file] = true
			}
		}
	}
	return selected, nil
}

func selectPath(root, arg string, markdownFiles map[string]bool, x *issues.Index) ([]string, error) {
	absolute, err := filepath.Abs(arg)
	if err != nil {
		return nil, err
	}
	info, statErr := os.Stat(absolute)
	if statErr != nil && !filepath.IsAbs(arg) {
		absolute = filepath.Join(root, filepath.FromSlash(arg))
		info, statErr = os.Stat(absolute)
	}
	if statErr != nil {
		match, found, err := x.Match(arg)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("No file, directory, or issue matches '%s'.", arg)
		}
		return []string{relative(root, match.Path)}, nil
	}
	rel := relative(root, absolute)
	if outside(rel) {
		return nil, fmt.Errorf("'%s' is outside the repo %s.", arg, root)
	}
	if !info.IsDir() {
		if !markdownFiles[rel] {
			return nil, fmt.Errorf("'%s' is not a Markdown file that lint checks. Give a .md file of the repo that is not ignored.", arg)
		}
		return []string{rel}, nil
	}
	var files []string
	for file := range markdownFiles {
		if rel == "." || strings.HasPrefix(file, rel+"/") {
			files = append(files, file)
		}
	}
	return files, nil
}

// changedFiles returns the files that changed since rev, with the changes of the working copy, as
// paths relative to root. It uses jj when root is in a jj workspace, else git. A deleted file is not
// in the result.
func changedFiles(root, rev string) ([]string, error) {
	type listing struct {
		separator string
		argv      []string
	}
	var top string
	var listings []listing
	if jjTop, err := vcsOutput(root, "jj", "root"); err == nil {
		top = strings.TrimSpace(jjTop)
		listings = []listing{{"\n", []string{"jj", "diff", "--name-only", "--from", rev, "--to", "@"}}}
	} else if gitTop, err := vcsOutput(root, "git", "rev-parse", "--show-toplevel"); err == nil {
		top = strings.TrimSpace(gitTop)
		// git diff against rev covers the commits since rev and the tracked changes of the working
		// copy. ls-files adds the new files that git does not track yet.
		listings = []listing{
			{"\x00", []string{"git", "diff", "--name-only", "-z", "--no-renames", rev, "--"}},
			{"\x00", []string{"git", "ls-files", "-z", "--others", "--exclude-standard", "--full-name"}},
		}
	} else {
		return nil, fmt.Errorf("--changed-since needs a jj or git repo, and %s is in neither.", root)
	}
	// jj and git give the real path of the repo, and root can hold a symbolic link.
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	if real, err := filepath.EvalSymlinks(top); err == nil {
		top = real
	}
	var files []string
	for _, l := range listings {
		output, err := vcsOutput(top, l.argv[0], l.argv[1:]...)
		if err != nil {
			return nil, fmt.Errorf("%s: %s", strings.Join(l.argv, " "), err)
		}
		for _, name := range strings.Split(output, l.separator) {
			if name == "" {
				continue
			}
			path := filepath.Join(top, filepath.FromSlash(name))
			if !fileExists(path) {
				continue
			}
			rel := relative(root, path)
			if !outside(rel) {
				files = append(files, rel)
			}
		}
	}
	return files, nil
}

// vcsOutput runs a jj or git command in dir and returns its stdout. The error holds its stderr.
func vcsOutput(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return "", fmt.Errorf("%w: %s", err, message)
		}
		return "", err
	}
	return string(output), nil
}
