// Package wikilink reads, finds, rewrites, and resolves the wikilinks of Markdown files as Obsidian
// and sisyphus do: a link in a fenced code block or in inline code is text, not a link.
package wikilink

import (
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/runewake2/sisyphus/internal/markdown"
)

var (
	// Pattern matches a wikilink. Its group 1 is the text between the brackets.
	Pattern = regexp.MustCompile(`\[\[([^\[\]\r\n]+)\]\]`)
	// InlineCodePattern matches a code span of single backticks, in which a link is text.
	InlineCodePattern = regexp.MustCompile("`[^`]*`")
)

// Link is a parsed link. SameFile is true for a link such as [[#Heading]], which points into its own
// document.
type Link struct {
	Target   string
	Heading  string
	SameFile bool
}

// Parse accepts [[target#heading|text]], #name, or a bare target.
func Parse(reference string) Link {
	r := strings.TrimSpace(reference)
	if !strings.HasPrefix(r, "[[") && strings.HasPrefix(r, "#") {
		r = r[1:]
	}
	r = strings.TrimPrefix(r, "[[")
	r = strings.TrimSuffix(r, "]]")
	r, _, _ = strings.Cut(r, "|")
	target, heading, _ := strings.Cut(r, "#")
	return Link{
		Target:   strings.TrimSpace(target),
		Heading:  strings.TrimSpace(heading),
		SameFile: strings.HasPrefix(r, "#"),
	}
}

// Target returns the target of reference, as Parse reads it.
func Target(reference string) string {
	return Parse(reference).Target
}

// Found is a link in the lines of a file. Line is from 1. InTable is true for a link in a row of a
// Markdown table.
type Found struct {
	Line    int
	Link    string
	InTable bool
}

// Find returns the links of lines.
func Find(lines []string) []Found {
	var found []Found
	for _, index := range markdown.OutsideCodeFences(lines) {
		text := InlineCodePattern.ReplaceAllString(lines[index], "")
		inTable := strings.HasPrefix(strings.TrimSpace(text), "|")
		for _, match := range Pattern.FindAllStringSubmatch(text, -1) {
			found = append(found, Found{Line: index + 1, Link: "[[" + match[1] + "]]", InTable: inTable})
		}
	}
	return found
}

// Change is one link that Rewrite changed. Line is from 1.
type Change struct {
	Line     int
	From, To string
}

// Rewrite returns content with each link target that replace changes, and the changes. replace gets
// the target and whether the link is in the YAML frontmatter. The heading, the text after "|", and
// the line endings of each link stay. A link to a heading of its own file, [[#Heading]], is not
// given to replace.
func Rewrite(content string, replace func(target string, inFrontmatter bool) (string, bool)) (string, []Change) {
	lines := strings.SplitAfter(content, "\n")
	var changes []Change
	var f markdown.Fence
	inFrontmatter := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if i == 0 && strings.TrimPrefix(trimmed, markdown.UTF8BOM) == "---" {
			inFrontmatter = true
			continue
		}
		if inFrontmatter && trimmed == "---" {
			inFrontmatter = false
			continue
		}
		if f.InCode(line) {
			continue
		}
		code := InlineCodePattern.FindAllStringIndex(line, -1)
		var rebuilt strings.Builder
		last := 0
		for _, match := range Pattern.FindAllStringSubmatchIndex(line, -1) {
			if slices.ContainsFunc(code, func(span []int) bool { return match[0] >= span[0] && match[0] < span[1] }) {
				continue
			}
			inner := line[match[2]:match[3]]
			end := strings.IndexAny(inner, "#|")
			if end < 0 {
				end = len(inner)
			}
			target := strings.TrimSpace(inner[:end])
			if target == "" {
				continue
			}
			replacement, ok := replace(target, inFrontmatter)
			if !ok {
				continue
			}
			link := "[[" + replacement + inner[end:] + "]]"
			changes = append(changes, Change{Line: i + 1, From: line[match[0]:match[1]], To: link})
			rebuilt.WriteString(line[last:match[0]])
			rebuilt.WriteString(link)
			last = match[1]
		}
		if last > 0 {
			rebuilt.WriteString(line[last:])
			lines[i] = rebuilt.String()
		}
	}
	return strings.Join(lines, ""), changes
}

// Rename returns content with each link whose target names a file in names changed to the new name,
// and the number of links that it changed. names maps an old file name, without directories and
// ".md", to the new one, for example "unreleased-fix-login" to "0.0.107". A target matches when its
// last path element, without ".md", is an old name, without regard to case. The new link has only the
// new name; the heading after "#" and the text after "|" stay.
func Rename(content string, names map[string]string) (string, int) {
	lower := map[string]string{}
	for old, renamed := range names {
		lower[strings.ToLower(old)] = renamed
	}
	changed, changes := Rewrite(content, func(target string, _ bool) (string, bool) {
		renamed, ok := lower[strings.ToLower(TrimMarkdownExtension(path.Base(strings.ReplaceAll(target, `\`, "/"))))]
		return renamed, ok
	})
	return changed, len(changes)
}

// TrimMarkdownExtension returns name without a final ".md", in any case.
func TrimMarkdownExtension(name string) string {
	if hasSuffixFold(name, ".md") {
		return name[:len(name)-3]
	}
	return name
}

func hasSuffixFold(s, suffix string) bool {
	return len(s) >= len(suffix) && strings.EqualFold(s[len(s)-len(suffix):], suffix)
}

// Candidate is a file that a link can point to. Relative is its path from the root of the Set, with
// "/", and starts with "../" for a file outside the root.
type Candidate struct {
	File     string
	Relative string
	keys     []string
}

// Set is the files that the links of a tracker can point to, sorted by path, with maps that find the
// files of a target without a scan of every file.
type Set struct {
	list []Candidate
	// exact maps a lowercase key (a path from the root, with or without ".md") to the indexes of the
	// candidates that have it.
	exact map[string][]int
	// suffix maps the lowercase part of a key after each "/" to the indexes of the candidates whose key
	// ends with "/" and that part, so that a target with "/" matches the end of a path.
	suffix     map[string][]int
	byRelative map[string]int
	// lookups counts the calls of Match. The maps exact and suffix are built only after scanLookups
	// calls: for a few links, one scan of the list costs less than building them.
	lookups int
}

// scanLookups is the number of lookups that scan the candidate list before the maps are built.
const scanLookups = 64

// NewSet returns the Set of files, which are absolute paths, with each path relative to root.
func NewSet(root string, files []string) *Set {
	set := &Set{byRelative: map[string]int{}}
	for _, file := range files {
		rel, err := filepath.Rel(root, file)
		if err != nil {
			rel = file
		}
		rel = filepath.ToSlash(rel)
		keys := []string{rel}
		if hasSuffixFold(rel, ".md") {
			keys = append(keys, TrimMarkdownExtension(rel))
		}
		set.list = append(set.list, Candidate{File: file, Relative: rel, keys: keys})
	}
	slices.SortFunc(set.list, func(a, b Candidate) int { return strings.Compare(a.Relative, b.Relative) })
	for i, c := range set.list {
		set.byRelative[c.Relative] = i
	}
	return set
}

// All returns every candidate, sorted by path.
func (s *Set) All() []Candidate {
	return s.list
}

// Lookup returns the candidate with the path relative from the root.
func (s *Set) Lookup(relative string) (Candidate, bool) {
	index, ok := s.byRelative[relative]
	if !ok {
		return Candidate{}, false
	}
	return s.list[index], true
}

// Match follows Obsidian: it matches a target by file name, with or without ".md", in any
// directory. A target with "/" matches the end of a path. An exact path from the root wins. With
// all, Match returns every candidate that matches in any way.
func (s *Set) Match(target string, all bool) []Candidate {
	target = strings.TrimLeft(target, "/")
	if target == "" {
		return nil
	}
	lower := strings.ToLower(target)
	s.lookups++
	if s.exact == nil && s.lookups > scanLookups {
		s.buildMaps()
	}
	var exact, partial []int
	if s.exact != nil {
		exact, partial = s.exact[lower], s.suffix[lower]
	} else {
		exact, partial = s.scan(target)
	}
	if all {
		merged := slices.Concat(exact, partial)
		slices.Sort(merged)
		return s.pick(slices.Compact(merged))
	}
	if len(exact) > 0 {
		return s.pick(exact)
	}
	return s.pick(partial)
}

// buildMaps fills exact and suffix, for a caller that looks up many links.
func (s *Set) buildMaps() {
	s.exact, s.suffix = map[string][]int{}, map[string][]int{}
	for i, c := range s.list {
		for _, key := range c.keys {
			lower := strings.ToLower(key)
			s.exact[lower] = appendIndex(s.exact[lower], i)
			for j := 0; j < len(lower); j++ {
				if lower[j] == '/' {
					s.suffix[lower[j+1:]] = appendIndex(s.suffix[lower[j+1:]], i)
				}
			}
		}
	}
}

// appendIndex appends i to indexes unless it is already the last one: the indexes of one candidate are
// added together, so this keeps each candidate once.
func appendIndex(indexes []int, i int) []int {
	if n := len(indexes); n > 0 && indexes[n-1] == i {
		return indexes
	}
	return append(indexes, i)
}

// scan finds the indexes of the candidates that target matches exactly and at the end of a path, with
// one pass over the list, for a caller that looks up only a few links.
func (s *Set) scan(target string) (exact, partial []int) {
	suffix := "/" + target
	for i, c := range s.list {
		if slices.ContainsFunc(c.keys, func(key string) bool { return strings.EqualFold(key, target) }) {
			exact = append(exact, i)
		}
		if slices.ContainsFunc(c.keys, func(key string) bool { return hasSuffixFold(key, suffix) }) {
			partial = append(partial, i)
		}
	}
	return exact, partial
}

func (s *Set) pick(indexes []int) []Candidate {
	result := make([]Candidate, len(indexes))
	for i, index := range indexes {
		result[i] = s.list[index]
	}
	return result
}
