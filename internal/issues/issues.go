// Package issues finds the issues of a tracker: the files below issues/<state>/, their names, and the
// rules that sisyphus list --ready and --blocked apply.
package issues

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/wikilink"
)

// States are the issue states, in the order of their directories in messages.
var States = []string{"open", "in-progress", "closed"}

// Resolutions, Priorities, and Efforts are the values of the enum fields of an issue.
var (
	Resolutions = []string{"completed", "abandoned"}
	Priorities  = []string{"critical", "high", "medium", "low"}
	Efforts     = []string{"small", "medium", "large", "x-large"}
)

var (
	namePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+){1,5}$`)
	// directoryPattern is the shape of each directory in a full issue name such as web/auth/fix-login-bug.
	directoryPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

func (x *Index) trace(path string) {
	if x.Trace != nil {
		x.Trace(path)
	}
}

func (x *Index) loadDocument(path string) (*issuefile.Document, error) {
	x.trace(path)
	return issuefile.Load(path)
}

func (x *Index) loadHeader(path string) (*issuefile.Document, error) {
	x.trace(path)
	return issuefile.LoadHeader(path)
}

// Cached returns the full document of path when the index already read it.
func (x *Index) Cached(path string) (*issuefile.Document, bool) {
	loaded, ok := x.docs[path]
	if !ok || loaded.err != nil || loaded.doc.HeaderOnly() {
		return nil, false
	}
	return loaded.doc, true
}

func relative(root, file string) string {
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(rel)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func hasSuffixFold(s, suffix string) bool {
	return len(s) >= len(suffix) && strings.EqualFold(s[len(s)-len(suffix):], suffix)
}

// Index is every issue that one command can see. A command builds it once, so that the command
// reads each state directory once and each issue file at most once. An Index does not see the edits
// after its first read: build a new one to see them.
type Index struct {
	Root string
	// dir is the issues directory: Root/issues, or the directory of OpenDirectory.
	dir string
	// Trace, when it is not nil, gets the path of each directory and file before the index reads it.
	Trace  func(path string)
	issues []File
	// exact maps a full name to its files, one for each state directory that has it.
	exact map[string][]File
	// shorter maps each shorter end of a full name, such as the bare file name, to its issues.
	shorter map[string][]File
	walked  bool
	docs    map[string]loadedDocument
	// headers holds documents that were read only up to the end of their frontmatter.
	headers map[string]loadedDocument
}

type loadedDocument struct {
	doc *issuefile.Document
	err error
}

// preloadMinimum is the smallest number of files that Preload reads on a pool of goroutines. For fewer
// files, starting the workers costs more than it saves.
const preloadMinimum = 32

// Preload reads the files of issues that the command has not read yet, with a bounded pool of
// goroutines, and keeps them in the same caches that Document and Header use, so that a command that
// needs many issues does not wait for one file at a time. Each file is still read once. withBody
// reads whole files; without it, only the frontmatter.
func (x *Index) Preload(issues []File, withBody bool) {
	cache, load := x.headers, x.loadHeader
	if withBody {
		cache, load = x.docs, x.loadDocument
	}
	var todo []File
	for _, issue := range issues {
		_, full := x.docs[issue.Path]
		_, cached := cache[issue.Path]
		if !full && !cached {
			todo = append(todo, issue)
		}
	}
	if len(todo) < preloadMinimum {
		return
	}
	results := make([]loadedDocument, len(todo))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), 16) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				doc, err := load(todo[i].Path)
				results[i] = loadedDocument{doc: doc, err: err}
			}
		}()
	}
	for i := range todo {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	for i, issue := range todo {
		cache[issue.Path] = results[i]
	}
}

// OpenDirectory returns the index of the issues directory dir, which can have another name than
// "issues". Root is the parent of dir.
func OpenDirectory(dir string) *Index {
	x := NewIndex(filepath.Dir(dir))
	x.dir = dir
	return x
}

// NewIndex returns the index of the tracker at root. It reads the state directories only when a
// method needs them.
func NewIndex(root string) *Index {
	return &Index{
		Root:    root,
		dir:     filepath.Join(root, "issues"),
		exact:   map[string][]File{},
		shorter: map[string][]File{},
		docs:    map[string]loadedDocument{},
		headers: map[string]loadedDocument{},
	}
}

// walk reads the state directories and their subdirectories, once, on the first call. A command that
// only looks up issues by full name never needs it (see Exact). Issues are sorted by full name.
func (x *Index) walk() {
	if x.walked {
		return
	}
	x.walked = true
	for _, state := range States {
		directory := filepath.Join(x.dir, state)
		x.trace(directory)
		_ = filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !hasSuffixFold(entry.Name(), ".md") {
				return nil
			}
			x.issues = append(x.issues, File{State: state, Path: path, Name: wikilink.TrimMarkdownExtension(relative(directory, path))})
			return nil
		})
	}
	slices.SortStableFunc(x.issues, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
	for _, issue := range x.issues {
		x.exact[issue.Name] = append(x.exact[issue.Name], issue)
		for i, r := range issue.Name {
			if r == '/' {
				end := issue.Name[i+1:]
				x.shorter[end] = append(x.shorter[end], issue)
			}
		}
	}
}

// All returns every issue, sorted by full name.
func (x *Index) All() []File {
	x.walk()
	return x.issues
}

// Exact returns the files of the issue with the full name name, one for each state directory that
// has it. Before the walk, it looks at issues/<state>/<name>.md directly for a valid (lowercase) name,
// so that a command that gets a full name does not read every state directory.
func (x *Index) Exact(name string) []File {
	if x.walked || !ValidName(name) {
		x.walk()
		return x.exact[name]
	}
	var found []File
	for _, state := range States {
		path := filepath.Join(x.dir, state, filepath.FromSlash(name)+".md")
		if fileExists(path) {
			found = append(found, File{State: state, Path: path, Name: name})
		}
	}
	return found
}

// Matches returns the issue files that name gives. A full name gives its own issue, even when it is
// also the end of a longer name. Otherwise name gives every issue whose full name ends with it, so
// that a bare file name gives the issue in any subdirectory. A name that Matches nothing is tried
// again in lowercase: valid issue names are lowercase, and wikilinks ignore case, as in Obsidian.
func (x *Index) Matches(name string) []File {
	if exact := x.Exact(name); len(exact) > 0 {
		return exact
	}
	x.walk()
	if shorter := x.shorter[name]; len(shorter) > 0 {
		return shorter
	}
	if lower := strings.ToLower(name); lower != name {
		return x.Matches(lower)
	}
	return nil
}

// Match finds the one issue that name gives. found is false when no issue matches. A name that gives
// more than one issue, or one issue in more than one state directory, is an error.
func (x *Index) Match(name string) (File, bool, error) {
	matches := x.Matches(name)
	if len(matches) == 0 {
		return File{}, false, nil
	}
	var names, paths []string
	for _, m := range matches {
		if !slices.Contains(names, m.Name) {
			names = append(names, m.Name)
		}
		paths = append(paths, relative(x.Root, m.Path))
	}
	if len(names) > 1 {
		return File{}, false, fmt.Errorf("'%s' matches more than one issue: %s. Use the full name, for example %s.", name, strings.Join(names, ", "), names[0])
	}
	if len(matches) > 1 {
		return File{}, false, fmt.Errorf("Issue '%s' exists in more than one state directory: %s. Remove the duplicate.", names[0], strings.Join(paths, ", "))
	}
	return matches[0], true, nil
}

// Canonical returns the full name of the one issue that reference gives. If no single issue matches,
// it returns the name in reference unchanged.
func (x *Index) Canonical(reference string) string {
	name := Name(reference)
	if match, found, err := x.Match(name); err == nil && found {
		return match.Name
	}
	return name
}

// Document parses the file of issue on the first call, and returns the same Document after that. A
// caller that changes the Document changes it for the rest of the command.
func (x *Index) Document(issue File) (*issuefile.Document, error) {
	if loaded, ok := x.docs[issue.Path]; ok {
		return loaded.doc, loaded.err
	}
	doc, err := x.loadDocument(issue.Path)
	x.docs[issue.Path] = loadedDocument{doc: doc, err: err}
	return doc, err
}

// Header returns the frontmatter of issue, for a caller that does not use the body: the full document
// when the command already read it, or else a document read only up to the end of its frontmatter.
// A caller must not save it: Save refuses a header.
func (x *Index) Header(issue File) (*issuefile.Document, error) {
	if loaded, ok := x.docs[issue.Path]; ok {
		return loaded.doc, loaded.err
	}
	if loaded, ok := x.headers[issue.Path]; ok {
		return loaded.doc, loaded.err
	}
	doc, err := x.loadHeader(issue.Path)
	x.headers[issue.Path] = loadedDocument{doc: doc, err: err}
	return doc, err
}

// File is one issue on disk. name is the full issue name: the path below issues/<state>/,
// without ".md", for example web/auth/fix-login-bug.
type File struct {
	State string
	Path  string
	Name  string
}

// ValidName reports whether name is a valid full issue name: 2-6 kebab-case words, optionally
// below kebab-case directories.
func ValidName(name string) bool {
	parts := strings.Split(name, "/")
	for _, directory := range parts[:len(parts)-1] {
		if !directoryPattern.MatchString(directory) {
			return false
		}
	}
	return namePattern.MatchString(parts[len(parts)-1])
}

func FilePath(root, state, name string) string {
	return filepath.Join(root, "issues", state, filepath.FromSlash(name)+".md")
}

// ParseDependsOn reads a depends-on frontmatter value, for example `["[[a]]", "[[b]]"]`, into issue
// names, for example ["a", "b"].
func ParseDependsOn(value string) []string {
	var names []string
	for _, item := range issuefile.ParseList(value) {
		if name := Name(issuefile.Unquote(item)); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// FormatDependsOn writes issue names back as a depends-on frontmatter value of quoted wikilinks.
func FormatDependsOn(names []string) string {
	items := make([]string, len(names))
	for i, name := range names {
		items[i] = issuefile.Quote("[[" + name + "]]")
	}
	return issuefile.FormatList(items)
}

// IssueName returns the issue name in reference: the link target without ".md". A path to an issue
// file loses everything up to and including issues/<state>/, so that only the full name remains.
func Name(reference string) string {
	target := wikilink.TrimMarkdownExtension(strings.Trim(strings.ReplaceAll(wikilink.Target(reference), `\`, "/"), "/"))
	target = strings.TrimPrefix(target, "./")
	for _, state := range States {
		marker := "issues/" + state + "/"
		if i := strings.LastIndex("/"+target, "/"+marker); i >= 0 {
			return target[i+len(marker):]
		}
	}
	return target
}

// IsBlocked reports whether doc depends on any issue that is not closed.
func IsBlocked(x *Index, doc *issuefile.Document) bool {
	return len(OpenDependencies(x, doc)) > 0
}

// OpenDependencies returns the full names of the depends-on issues of doc that are not closed.
func OpenDependencies(x *Index, doc *issuefile.Document) []string {
	var open []string
	for _, dep := range ParseDependsOn(doc.Get("depends-on")) {
		match, found, err := x.Match(dep)
		if err == nil && found && match.State != "closed" {
			open = append(open, match.Name)
		}
	}
	return open
}

// ParentsWithOpenSubIssues returns the full names of the issues that have a sub-issue that is not
// closed. Such an issue waits on its sub-issues, so it is not ready.
func ParentsWithOpenSubIssues(x *Index) map[string]bool {
	parents := map[string]bool{}
	x.Preload(x.All(), false)
	for _, issue := range x.All() {
		if issue.State == "closed" {
			continue
		}
		if doc, err := x.Header(issue); err == nil {
			if parent := x.Canonical(doc.Get("parent")); parent != "" {
				parents[parent] = true
			}
		}
	}
	return parents
}

// keyPrefix reports whether line starts like a frontmatter field: a key of letters, "_" or "-",
// then a colon.
func keyPrefix(line string) bool {
	key, _, ok := strings.Cut(line, ":")
	return ok && key != "" && strings.Trim(key, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_-") == ""
}

// Problems returns what is wrong with an issue file that sisyphus could read: frontmatter
// lines that sisyphus cannot read as one "key: value" field, values that open a quote, a list, or a
// map and do not close it, a state field that does not match the state directory, and enum fields
// with a value that is not valid. It does not check relationships or wikilinks; sisyphus lint does.
func Problems(issue File, doc *issuefile.Document) []string {
	var problems []string
	for _, line := range doc.Front {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !keyPrefix(line) {
			problems = append(problems, fmt.Sprintf("the frontmatter line %q is not a \"key: value\" field", line))
			continue
		}
		f, ok := issuefile.ParseField(line)
		if !ok {
			problems = append(problems, fmt.Sprintf("the frontmatter line %q has a value that sisyphus cannot read", line))
			continue
		}
		if problem := valueProblem(f.Value); problem != "" {
			problems = append(problems, fmt.Sprintf("the value of '%s' %s", f.Key, problem))
		}
	}
	if recorded := doc.Get("state"); recorded != issue.State {
		problems = append(problems, fmt.Sprintf("its state field is '%s', but it is in issues/%s/", recorded, issue.State))
	}
	for _, field := range []struct {
		key     string
		choices []string
		empty   bool
	}{
		{"priority", Priorities, false},
		{"effort", Efforts, false},
		{"resolution", Resolutions, true},
	} {
		value := doc.Get(field.key)
		if value == "" && field.empty {
			continue
		}
		if !slices.Contains(field.choices, value) {
			problems = append(problems, fmt.Sprintf("its %s '%s' is not one of: %s", field.key, value, strings.Join(field.choices, ", ")))
		}
	}
	return problems
}

// valueProblem checks the shape of one frontmatter value: a double-quoted value must be a valid
// string, and a value that opens a quote, a flow list, or a flow map must close it.
func valueProblem(value string) string {
	switch {
	case value == "":
		return ""
	case strings.HasPrefix(value, `"`):
		var unquoted string
		if len(value) < 2 || !strings.HasSuffix(value, `"`) || json.Unmarshal([]byte(value), &unquoted) != nil {
			return "is not a valid double-quoted string"
		}
	case strings.HasPrefix(value, "'"):
		if len(value) < 2 || !strings.HasSuffix(value, "'") {
			return "opens a single quote and does not close it"
		}
	case strings.HasPrefix(value, "["):
		if !strings.HasSuffix(value, "]") {
			return "opens a list with '[' and does not close it with ']'"
		}
	case strings.HasPrefix(value, "{"):
		if !strings.HasSuffix(value, "}") {
			return "opens a map with '{' and does not close it with '}'"
		}
	}
	return ""
}
