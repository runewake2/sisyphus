// Package tracker loads a sisyphus issue tracker from disk: the Markdown issue files below
// issues/<state>/, their frontmatter, their sections, and the links between issues.
package tracker

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// States are the issue states, in the order that sisyphus list sorts them.
var States = []string{"in-progress", "open", "closed"}

var priorityRank = map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3}

// Issue is one issue file. Fields that come from links hold full issue names after Load resolves
// them; a link that names no issue keeps its target text and appears in Missing.
type Issue struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	Title      string   `json:"title"`
	State      string   `json:"state"`
	Resolution string   `json:"resolution,omitempty"`
	Priority   string   `json:"priority"`
	Effort     string   `json:"effort"`
	Tags       []string `json:"tags"`
	Project    string   `json:"project"`
	Component  string   `json:"component,omitempty"`
	Created    string   `json:"created,omitempty"`
	Closed     string   `json:"closed,omitempty"`
	// Started is the first time that a commit moved the issue to in-progress, in RFC 3339.
	Started string `json:"started,omitempty"`
	// Changed is the time of the newest commit that changed the issue file, in RFC 3339.
	Changed    string            `json:"changed,omitempty"`
	Owner      string            `json:"owner,omitempty"`
	Creator    string            `json:"creator,omitempty"`
	Approver   string            `json:"approver,omitempty"`
	Bookmark   string            `json:"bookmark,omitempty"`
	Workspaces []string          `json:"workspaces,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Remote     string            `json:"remote,omitempty"`

	Parent       string   `json:"parent,omitempty"`
	DependsOn    []string `json:"dependsOn,omitempty"`
	DeferredFrom string   `json:"deferredFrom,omitempty"`
	Mentions     []string `json:"mentions,omitempty"`
	Missing      []string `json:"missing,omitempty"`

	// Available follows sisyphus graph: not closed, with no open dependency and no open sub-issue.
	Available bool `json:"available"`
	// Blocked follows sisyphus list --blocked: a depends-on issue exists and is not closed.
	Blocked  bool     `json:"blocked"`
	Children []string `json:"children,omitempty"`

	Tasks     int `json:"tasks"`
	TasksDone int `json:"tasksDone"`
	// Checks counts the acceptance criteria with a check that sisyphus run-checks runs, and
	// ChecksDone those of them with a ticked checkbox: the result of the last run.
	Checks     int `json:"checks,omitempty"`
	ChecksDone int `json:"checksDone,omitempty"`
	// ChecksFailing counts the checks whose last run failed: they have [failed:: <date>].
	ChecksFailing int `json:"checksFailing,omitempty"`
	Words         int `json:"words"`

	Problems []string `json:"problems,omitempty"`

	body     string
	criteria []Criterion
	scripts  []Script
}

// Body returns the Markdown body of an issue, without its frontmatter.
func (t *Tracker) Body(issue *Issue) string {
	return issue.body
}

// Criteria returns the checkbox items of the Acceptance criteria section, each with its check.
func (issue *Issue) Criteria() []Criterion {
	return issue.criteria
}

// Scripts returns the check scripts of the Checks section.
func (issue *Issue) Scripts() []Script {
	return issue.scripts
}

// EdgeKind names the relation that an Edge draws.
type EdgeKind string

const (
	EdgeParent    EdgeKind = "parent"
	EdgeDependsOn EdgeKind = "depends-on"
	EdgeDeferred  EdgeKind = "deferred-from"
	EdgeMention   EdgeKind = "mention"
)

// Edge goes from the issue that comes first to the issue that comes after, as in sisyphus graph:
// parent to sub-issue, dependency to dependent, origin to deferred issue, and mentioner to mentioned.
type Edge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Kind EdgeKind `json:"kind"`
}

// Tracker is one loaded snapshot of the issues directory.
type Tracker struct {
	Root     string    `json:"root"`
	LoadedAt time.Time `json:"loadedAt"`
	Version  string    `json:"version"`
	Issues   []*Issue  `json:"issues"`
	Edges    []Edge    `json:"edges"`
	// Events is the git history of the issue files, newest first. ApplyHistory sets it.
	Events []Event `json:"events"`

	byName map[string]*Issue
	byFile map[string][]*Issue
}

type frontmatter struct {
	Title        string         `yaml:"title"`
	State        string         `yaml:"state"`
	Resolution   string         `yaml:"resolution"`
	Priority     string         `yaml:"priority"`
	Effort       string         `yaml:"effort"`
	Tags         []string       `yaml:"tags"`
	Created      string         `yaml:"created"`
	Closed       string         `yaml:"closed"`
	Owner        string         `yaml:"owner"`
	Creator      string         `yaml:"creator"`
	Approver     string         `yaml:"approver"`
	Bookmark     string         `yaml:"bookmark"`
	Workspaces   []string       `yaml:"workspaces"`
	Metadata     map[string]any `yaml:"metadata"`
	DeferredFrom string         `yaml:"deferred-from"`
	Parent       string         `yaml:"parent"`
	DependsOn    []string       `yaml:"depends-on"`
	Remote       string         `yaml:"remote"`
}

// Load reads every issue below root/<state>/ and resolves the links between them.
func Load(root string) (*Tracker, error) {
	t := &Tracker{Root: root, LoadedAt: time.Now(), byName: map[string]*Issue{}, byFile: map[string][]*Issue{}}
	version, err := Signature(root)
	if err != nil {
		return nil, err
	}
	t.Version = version
	for _, state := range States {
		dir := filepath.Join(root, state)
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) && path == dir {
					return fs.SkipDir
				}
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			issue, err := readIssue(path, state, filepath.ToSlash(strings.TrimSuffix(rel, ".md")))
			if err != nil {
				return err
			}
			issue.Path, _ = filepath.Rel(root, path)
			t.Issues = append(t.Issues, issue)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for _, issue := range t.Issues {
		t.byName[issue.Name] = issue
		base := pathBase(issue.Name)
		t.byFile[base] = append(t.byFile[base], issue)
	}
	t.link()
	t.sort()
	return t, nil
}

// Signature changes when any issue file under root is added, removed, or written.
func Signature(root string) (string, error) {
	var count, size int64
	var newest time.Time
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		count++
		size += info.Size()
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d-%d-%d", count, size, newest.UnixNano()), nil
}

func readIssue(path, dirState, name string) (*Issue, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	head, body, ok := splitFrontmatter(raw)
	issue := &Issue{Name: name, State: dirState}
	if !ok {
		issue.Problems = append(issue.Problems, "the file has no frontmatter")
		issue.body = string(raw)
	} else {
		issue.body = body
		var fm frontmatter
		if err := yaml.Unmarshal(head, &fm); err != nil {
			issue.Problems = append(issue.Problems, "the frontmatter is not valid YAML: "+err.Error())
		}
		issue.apply(fm)
	}
	if issue.State != dirState {
		issue.Problems = append(issue.Problems, fmt.Sprintf("the state is %q, but the file is in %s/", issue.State, dirState))
		issue.State = dirState
	}
	if issue.Title == "" {
		issue.Title = name
	}
	if issue.Project == "" {
		issue.Project, _, _ = strings.Cut(name, "/")
	}
	issue.Tasks, issue.TasksDone = countTasks(issue.body)
	// The body is the end of the file, so the lines before it give the line numbers of the file.
	bodyStart := strings.Count(string(raw), "\n") - strings.Count(issue.body, "\n")
	criteria, scripts, problems := parseChecks(issue.body)
	for _, s := range scripts {
		s.Line += bodyStart + 1
		issue.scripts = append(issue.scripts, s)
	}
	for _, c := range criteria {
		c.Line += bodyStart + 1
		issue.criteria = append(issue.criteria, c)
		if (c.Command != "" || c.Script != "") && c.Status != "cancelled" {
			issue.Checks++
			if c.Done {
				issue.ChecksDone++
			}
			if !c.Done && c.FailingSince != "" {
				issue.ChecksFailing++
			}
		}
	}
	for _, p := range problems {
		issue.Problems = append(issue.Problems, fmt.Sprintf("line %d: %s", bodyStart+p.line+1, p.problem))
	}
	issue.Words = len(strings.Fields(issue.body))
	return issue, nil
}

func (issue *Issue) apply(fm frontmatter) {
	issue.Title = fm.Title
	if fm.State != "" {
		issue.State = fm.State
	}
	issue.Resolution = fm.Resolution
	issue.Priority = orDefault(fm.Priority, "medium")
	issue.Effort = orDefault(fm.Effort, "medium")
	issue.Tags = fm.Tags
	issue.Created = issue.date("created", fm.Created)
	issue.Closed = issue.date("closed", fm.Closed)
	issue.Owner = fm.Owner
	issue.Creator = fm.Creator
	issue.Approver = fm.Approver
	issue.Bookmark = fm.Bookmark
	issue.Workspaces = fm.Workspaces
	issue.Remote = fm.Remote
	issue.Parent = linkTarget(fm.Parent)
	issue.DeferredFrom = linkTarget(fm.DeferredFrom)
	for _, dep := range fm.DependsOn {
		if target := linkTarget(dep); target != "" {
			issue.DependsOn = append(issue.DependsOn, target)
		}
	}
	if len(fm.Metadata) > 0 {
		issue.Metadata = map[string]string{}
		for k, v := range fm.Metadata {
			issue.Metadata[k] = fmt.Sprint(v)
		}
	}
	for _, tag := range fm.Tags {
		if p, ok := strings.CutPrefix(tag, "project/"); ok && issue.Project == "" {
			issue.Project = p
		}
	}
	// The component is the directory between the project and the file name, as the tracker files it.
	if parts := strings.Split(issue.Name, "/"); len(parts) > 2 {
		issue.Component = parts[1]
	}
	if issue.State == "closed" && issue.Resolution == "" {
		issue.Resolution = "completed"
	}
}

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// date returns value when it is a YYYY-MM-DD date. Otherwise it records a problem and returns "",
// so that one template placeholder does not break every chart of dates.
func (issue *Issue) date(field, value string) string {
	if value == "" || datePattern.MatchString(value) {
		return value
	}
	issue.Problems = append(issue.Problems, fmt.Sprintf("the %s date %q is not YYYY-MM-DD", field, value))
	return ""
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func splitFrontmatter(raw []byte) (head []byte, body string, ok bool) {
	raw = bytes.TrimPrefix(raw, []byte("\uFEFF"))
	if !bytes.HasPrefix(raw, []byte("---\n")) && !bytes.HasPrefix(raw, []byte("---\r\n")) {
		return nil, "", false
	}
	rest := raw[bytes.IndexByte(raw, '\n')+1:]
	for i := 0; i < len(rest); {
		end := bytes.IndexByte(rest[i:], '\n')
		line := rest[i:]
		if end >= 0 {
			line = rest[i : i+end]
		}
		if string(bytes.TrimRight(line, "\r ")) == "---" {
			next := len(rest)
			if end >= 0 {
				next = i + end + 1
			}
			return rest[:i], string(rest[next:]), true
		}
		if end < 0 {
			break
		}
		i += end + 1
	}
	return nil, "", false
}

var (
	wikilinkPattern = regexp.MustCompile(`\[\[([^\[\]\r\n]+)\]\]`)
	taskPattern     = regexp.MustCompile(`(?m)^\s*[-*+] \[([ xX/-])\] `)
)

// linkTarget returns the target of [[target#heading|text]], or of a bare target, without ".md".
func linkTarget(reference string) string {
	r := strings.TrimSpace(reference)
	r = strings.TrimPrefix(r, "[[")
	r = strings.TrimSuffix(r, "]]")
	r, _, _ = strings.Cut(r, "|")
	r, _, _ = strings.Cut(r, "#")
	r = strings.TrimSuffix(strings.TrimSpace(r), ".md")
	for _, state := range States {
		if i := strings.LastIndex("/"+r, "/issues/"+state+"/"); i >= 0 {
			return r[i+len("issues/"+state+"/"):]
		}
	}
	return r
}

func pathBase(name string) string {
	return name[strings.LastIndex(name, "/")+1:]
}

// Resolve returns the issue that a link target names: the issue with that full name, or else the
// one issue with that file name. It returns nil when no issue or more than one issue matches.
func (t *Tracker) Resolve(target string) *Issue {
	target = linkTarget(target)
	if issue, ok := t.byName[target]; ok {
		return issue
	}
	if strings.Contains(target, "/") {
		return nil
	}
	if matches := t.byFile[target]; len(matches) == 1 {
		return matches[0]
	}
	return nil
}

// Issue returns the issue with this name, in any form that Resolve accepts.
func (t *Tracker) Issue(name string) *Issue {
	return t.Resolve(name)
}

func (t *Tracker) link() {
	// The web app iterates edges, so a tracker without links sends [] and not null.
	t.Edges = []Edge{}
	canonical := func(issue *Issue, target string) (string, bool) {
		if target == "" {
			return "", false
		}
		if match := t.Resolve(target); match != nil {
			return match.Name, true
		}
		issue.Missing = appendUnique(issue.Missing, target)
		return target, false
	}
	for _, issue := range t.Issues {
		var ok bool
		if issue.Parent, ok = canonical(issue, issue.Parent); ok {
			t.Edges = append(t.Edges, Edge{From: issue.Parent, To: issue.Name, Kind: EdgeParent})
		}
		for i, dep := range issue.DependsOn {
			name, ok := canonical(issue, dep)
			issue.DependsOn[i] = name
			if ok {
				t.Edges = append(t.Edges, Edge{From: name, To: issue.Name, Kind: EdgeDependsOn})
			}
		}
		// A deferred-from value may be a jj bookmark instead of an issue, so a miss is no problem.
		if issue.DeferredFrom != "" {
			if match := t.Resolve(issue.DeferredFrom); match != nil {
				issue.DeferredFrom = match.Name
				t.Edges = append(t.Edges, Edge{From: match.Name, To: issue.Name, Kind: EdgeDeferred})
			}
		}
	}
	structural := map[[2]string]bool{}
	for _, e := range t.Edges {
		structural[[2]string{e.From, e.To}] = true
		structural[[2]string{e.To, e.From}] = true
	}
	for _, issue := range t.Issues {
		for _, target := range BodyLinks(issue.body) {
			match := t.Resolve(target)
			if match == nil || match == issue {
				continue
			}
			if slices.Contains(issue.Mentions, match.Name) {
				continue
			}
			issue.Mentions = append(issue.Mentions, match.Name)
			if !structural[[2]string{issue.Name, match.Name}] {
				t.Edges = append(t.Edges, Edge{From: issue.Name, To: match.Name, Kind: EdgeMention})
			}
		}
	}
	openChildren := map[string]bool{}
	for _, issue := range t.Issues {
		if parent := t.byName[issue.Parent]; parent != nil {
			parent.Children = append(parent.Children, issue.Name)
			if issue.State != "closed" {
				openChildren[parent.Name] = true
			}
		}
	}
	for _, issue := range t.Issues {
		for _, dep := range issue.DependsOn {
			if match := t.byName[dep]; match != nil && match.State != "closed" {
				issue.Blocked = true
			}
		}
		issue.Available = issue.State != "closed" && !issue.Blocked && !openChildren[issue.Name]
		sort.Strings(issue.Children)
	}
}

// BodyLinks returns the wikilink targets in a Markdown body, outside code spans and fenced code.
func BodyLinks(body string) []string {
	var targets []string
	for _, line := range proseLines(body) {
		for _, m := range wikilinkPattern.FindAllStringSubmatch(line, -1) {
			if target := linkTarget(m[1]); target != "" {
				targets = append(targets, target)
			}
		}
	}
	return targets
}

var codeSpanPattern = regexp.MustCompile("`[^`]*`")

// proseLines returns the lines of body outside fenced code blocks, with code spans removed.
func proseLines(body string) []string {
	var lines []string
	var f fence
	for _, line := range strings.Split(body, "\n") {
		if f.inCode(line) {
			continue
		}
		lines = append(lines, codeSpanPattern.ReplaceAllString(line, ""))
	}
	return lines
}

func countTasks(body string) (total, done int) {
	for _, line := range proseLines(body) {
		// A cancelled task is not work that remains, so it counts in neither number.
		if m := taskPattern.FindStringSubmatch(line); m != nil && m[1] != "-" {
			total++
			if m[1] == "x" || m[1] == "X" {
				done++
			}
		}
	}
	return total, done
}

func appendUnique(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// sort orders issues as sisyphus list does: by state, then priority, then name.
func (t *Tracker) sort() {
	stateRank := map[string]int{}
	for i, s := range States {
		stateRank[s] = i
	}
	sort.SliceStable(t.Issues, func(i, j int) bool {
		a, b := t.Issues[i], t.Issues[j]
		if stateRank[a.State] != stateRank[b.State] {
			return stateRank[a.State] < stateRank[b.State]
		}
		if priorityRank[a.Priority] != priorityRank[b.Priority] {
			return priorityRank[a.Priority] < priorityRank[b.Priority]
		}
		return a.Name < b.Name
	})
}
