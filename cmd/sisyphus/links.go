package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/runewake2/sisyphus/internal/markdown"
	"github.com/runewake2/sisyphus/internal/wikilink"
)

type linkRow struct {
	Line     int    `json:"line"`
	Link     string `json:"link"`
	Status   string `json:"status"`
	Resolved string `json:"resolved"`
}

// issueName returns the issue name in reference: the link target without ".md". A path to an issue
// file loses everything up to and including issues/<state>/, so that only the full name remains.
func issueName(reference string) string {
	target := trimMarkdownExtension(strings.Trim(strings.ReplaceAll(wikilink.Target(reference), `\`, "/"), "/"))
	target = strings.TrimPrefix(target, "./")
	for _, state := range states {
		marker := "issues/" + state + "/"
		if i := strings.LastIndex("/"+target, "/"+marker); i >= 0 {
			return target[i+len(marker):]
		}
	}
	return target
}

// repoCandidates finds every file that a wikilink of the tracker at root can point to: every file of
// the working copy that holds root, as Obsidian does with a vault at the root of the repo. A tracker
// below another one ("sisyphus init --nested") so resolves links to the documents of the whole repo.
// Paths stay relative to root: a file outside it has a path that starts with "../".
func repoCandidates(root string) *wikilink.Set {
	return wikilink.NewSet(root, repoFiles(vaultRoot(root)))
}

// vaultRoot returns the directory whose files wikilinks resolve against: the root of the jj or git
// working copy that holds root, or root itself when there is none.
func vaultRoot(root string) string {
	if _, workingCopy, ok := findSharedState(root); ok {
		return workingCopy
	}
	return root
}

// outside reports whether a path relative to the tracker root is outside it.
func outside(relativePath string) bool {
	return relativePath == ".." || strings.HasPrefix(relativePath, "../")
}

func resolveLink(root, link string, all, absolute bool) ([]string, error) {
	target := wikilink.Target(link)
	if target == "" {
		return nil, fmt.Errorf("'%s' does not contain a link target.", link)
	}
	matches := repoCandidates(root).Match(target, all)
	if len(matches) == 0 {
		return nil, fmt.Errorf("No file matches '%s'.", link)
	}
	if !all && len(matches) > 1 {
		return nil, fmt.Errorf(
			"'%s' is ambiguous. It matches: %s. Add more of the path, for example [[%s]], or use --all.",
			link, joinRelative(matches), trimMarkdownExtension(matches[0].Relative))
	}
	return paths(matches, absolute), nil
}

func listLinks(root, document string, absolute bool) (string, []linkRow, error) {
	checker := newLinkChecker(root)
	file, err := findDocument(checker.candidates, document)
	if err != nil {
		return "", nil, err
	}
	rows, err := checker.rows(file, absolute)
	return relative(root, file), rows, err
}

// linkChecker resolves the wikilinks of documents against one walk of the repo, and reads the
// headings of each target file once, so that sisyphus lint can check every document cheaply.
type linkChecker struct {
	root       string
	candidates *wikilink.Set
	headingsOf map[string][]string
}

func newLinkChecker(root string) *linkChecker {
	return &linkChecker{root: root, candidates: repoCandidates(root), headingsOf: map[string][]string{}}
}

func (c *linkChecker) hasHeading(file, heading string) bool {
	if _, ok := c.headingsOf[file]; !ok {
		c.headingsOf[file] = headings(file)
	}
	return slices.ContainsFunc(c.headingsOf[file], func(h string) bool { return strings.EqualFold(h, heading) })
}

// rows returns one row for each wikilink in file, with its status: ok, missing, ambiguous,
// missing-heading, or alias-in-table. A link with an alias (the | of [[target|text]]) in a table row
// is alias-in-table even when it resolves, because Markdown reads its | as the end of the table cell.
func (c *linkChecker) rows(file string, absolute bool) ([]linkRow, error) {
	trace(file)
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return c.rowsOf(file, markdown.SplitLines(string(content)), absolute), nil
}

// rowsOf is rows for a file whose lines the caller already has, for example from the issue index.
func (c *linkChecker) rowsOf(file string, lines []string, absolute bool) []linkRow {
	fileRelative := relative(c.root, file)
	c.headingsOf[file] = markdown.Headings(lines)

	rows := []linkRow{}
	for _, found := range wikilink.Find(lines) {
		link := wikilink.Parse(found.Link)
		var matches []wikilink.Candidate
		if link.Target == "" && link.SameFile {
			if candidate, ok := c.candidates.Lookup(fileRelative); ok {
				matches = append(matches, candidate)
			}
		} else {
			matches = c.candidates.Match(link.Target, false)
		}
		status := "ambiguous"
		switch len(matches) {
		case 0:
			status = "missing"
		case 1:
			status = "ok"
		}
		if status == "ok" &&
			link.Heading != "" &&
			!strings.HasPrefix(link.Heading, "^") &&
			hasSuffixFold(matches[0].Relative, ".md") &&
			!c.hasHeading(matches[0].File, link.Heading) {
			status = "missing-heading"
		}
		if status == "ok" && found.InTable && strings.Contains(found.Link, "|") {
			status = "alias-in-table"
		}
		rows = append(rows, linkRow{
			Line:     found.Line,
			Link:     found.Link,
			Status:   status,
			Resolved: strings.Join(paths(matches, absolute), ", "),
		})
	}
	return rows
}

func findDocument(candidates *wikilink.Set, document string) (string, error) {
	if path, err := filepath.Abs(document); err == nil && fileExists(path) {
		return path, nil
	}
	matches := candidates.Match(wikilink.Target(document), false)
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("No file matches '%s'.", document)
	case 1:
		return matches[0].File, nil
	default:
		return "", fmt.Errorf("'%s' is ambiguous. It matches: %s.", document, joinRelative(matches))
	}
}

func headings(file string) []string {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	return markdown.Headings(markdown.SplitLines(string(content)))
}

func paths(matches []wikilink.Candidate, absolute bool) []string {
	result := make([]string, 0, len(matches))
	for _, m := range matches {
		if absolute {
			result = append(result, m.File)
		} else {
			result = append(result, m.Relative)
		}
	}
	return result
}

func joinRelative(matches []wikilink.Candidate) string {
	return strings.Join(paths(matches, false), ", ")
}
