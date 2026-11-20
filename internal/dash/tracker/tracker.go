// Package tracker loads a sisyphus issue tracker from disk: the Markdown issue files below
// issues/<state>/, their frontmatter, their sections, and the links between issues.
package tracker

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/issues"
	"github.com/runewake2/sisyphus/internal/markdown"
	"github.com/runewake2/sisyphus/internal/wikilink"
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
	doc      *issuefile.Document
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
	index  *issues.Index
}

// Load reads every issue below root/<state>/ and resolves the links between them, with the rules of
// sisyphus: the same parser, the same names, and the same ready and blocked states.
func Load(root string) (*Tracker, error) {
	t := &Tracker{Root: root, LoadedAt: time.Now(), byName: map[string]*Issue{}, index: issues.OpenDirectory(root)}
	version, err := Signature(root)
	if err != nil {
		return nil, err
	}
	t.Version = version
	for _, file := range t.index.All() {
		doc, err := t.index.Document(file)
		issue := readIssue(file, doc, err)
		issue.Path, _ = filepath.Rel(root, file.Path)
		t.Issues = append(t.Issues, issue)
		t.byName[issue.Name] = issue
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

// readIssue returns the issue of file, with the problems that sisyphus lint reports for it.
func readIssue(file issues.File, doc *issuefile.Document, err error) *Issue {
	// The web app reads tags without a nil check, so an issue always sends a list.
	issue := &Issue{Name: file.Name, State: file.State, Title: file.Name, Priority: "medium", Effort: "medium", Tags: []string{}}
	if err != nil {
		issue.Problems = append(issue.Problems, err.Error())
		issue.Project, _, _ = strings.Cut(file.Name, "/")
		return issue
	}
	issue.doc = doc
	issue.body = strings.Join(doc.Body, "\n") + "\n"
	issue.apply(doc)
	issue.Problems = append(issue.Problems, issues.Problems(file, doc)...)
	if issue.Project == "" {
		issue.Project, _, _ = strings.Cut(file.Name, "/")
	}
	issue.Tasks, issue.TasksDone = countTasks(doc.Body)
	// The body starts after the frontmatter and its two "---" lines.
	criteria, scripts, problems := readChecks(doc.Body, len(doc.Front)+3)
	issue.criteria, issue.scripts = criteria, scripts
	for _, c := range criteria {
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
	issue.Problems = append(issue.Problems, problems...)
	issue.Words = len(strings.Fields(issue.body))
	return issue
}

func (issue *Issue) apply(doc *issuefile.Document) {
	if title := doc.Get("title"); title != "" {
		issue.Title = title
	}
	issue.Resolution = doc.Get("resolution")
	issue.Priority = orDefault(doc.Get("priority"), "medium")
	issue.Effort = orDefault(doc.Get("effort"), "medium")
	if tags := issuefile.ParseList(doc.Get("tags")); tags != nil {
		issue.Tags = tags
	}
	issue.Created = issue.date("created", doc.Get("created"))
	issue.Closed = issue.date("closed", doc.Get("closed"))
	issue.Owner = doc.Get("owner")
	issue.Creator = doc.Get("creator")
	issue.Approver = doc.Get("approver")
	issue.Bookmark = doc.Get("bookmark")
	issue.Workspaces = issuefile.ParseList(doc.Get("workspaces"))
	issue.Remote = doc.Get("remote")
	issue.Parent = issues.Name(doc.Get("parent"))
	issue.DeferredFrom = issues.Name(doc.Get("deferred-from"))
	issue.DependsOn = issues.ParseDependsOn(doc.Get("depends-on"))
	if metadata := issuefile.ParseMetadata(doc.Get("metadata")); len(metadata) > 0 {
		issue.Metadata = metadata
	}
	for _, tag := range issue.Tags {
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

var taskPattern = regexp.MustCompile(`^\s*[-*+] \[([ xX/-])\] `)

// Resolve returns the issue that a link target names, as sisyphus finds it: the issue with that full
// name, or else the one issue whose full name ends with the target. It returns nil when no issue or
// more than one issue matches.
func (t *Tracker) Resolve(target string) *Issue {
	match, found, err := t.index.Match(issues.Name(target))
	if err != nil || !found {
		return nil
	}
	return t.byName[match.Name]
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
		for _, target := range BodyLinks(issue.docBody()) {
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
	for _, issue := range t.Issues {
		if parent := t.byName[issue.Parent]; parent != nil {
			parent.Children = append(parent.Children, issue.Name)
		}
	}
	waitsOnSubIssues := issues.ParentsWithOpenSubIssues(t.index)
	for _, issue := range t.Issues {
		issue.Blocked = issue.doc != nil && issues.IsBlocked(t.index, issue.doc)
		issue.Available = issue.State != "closed" && !issue.Blocked && !waitsOnSubIssues[issue.Name]
		sort.Strings(issue.Children)
	}
}

// BodyLinks returns the targets of the wikilinks in the lines of a Markdown body, outside code, as
// issue names.
func BodyLinks(body []string) []string {
	var targets []string
	for _, found := range wikilink.Find(body) {
		if target := issues.Name(found.Link); target != "" {
			targets = append(targets, target)
		}
	}
	return targets
}

func countTasks(body []string) (total, done int) {
	for _, index := range markdown.OutsideCodeFences(body) {
		line := wikilink.InlineCodePattern.ReplaceAllString(body[index], "")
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

func (issue *Issue) docBody() []string {
	if issue.doc == nil {
		return nil
	}
	return issue.doc.Body
}
