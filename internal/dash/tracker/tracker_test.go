package tracker

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const template = `## Summary

<One or two sentences. Tell what must change and why.>

## Acceptance criteria

<Each item is one condition that must be true before the issue is complete.>

- [ ] <Condition>

## Resolution

<Complete this section when you close the issue.
- Completed: tell what was done. Link to the changelog version, for example ` + "`[[0.0.5]]`" + `.>
`

// write writes an issue file. A frontmatter without priority or effort gets "medium", so that the
// file is a valid issue for sisyphus lint.
func write(t *testing.T, root, path, frontmatter, body string) {
	t.Helper()
	for _, key := range []string{"priority", "effort"} {
		if !strings.Contains("\n"+frontmatter, "\n"+key+":") {
			frontmatter += "\n" + key + ": medium"
		}
	}
	full := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("---\n"+frontmatter+"\n---\n\n"+body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) *Tracker {
	t.Helper()
	root := t.TempDir()
	write(t, root, "open/corp/ci/epic.md", `title: "The epic"
state: open
priority: high
effort: large
tags: [feature, project/corp, ci]
created: 2026-10-01
metadata: {project: "/home/ubuntu/dev/corp", session-id: "abc"}`, "# The epic\n\n## Summary\n\nSee [[child-one]] and `[[not-a-link]]`.\n")
	write(t, root, "open/corp/ci/child-one.md", `title: Child one
state: open
priority: medium
tags: [project/corp]
parent: "[[corp/ci/epic]]"
depends-on: ["[[dep]]"]`, "# Child one\n\n## Summary\n\nMentions [[corp/other/dep]] and [[unique-elsewhere#Heading|alias]].\n\n```\n[[epic]]\n```\n\n- [x] done\n- [ ] todo\n")
	write(t, root, "closed/corp/ci/child-two.md", `title: Child two
state: closed
parent: "[[epic]]"`, "# Child two\n")
	write(t, root, "in-progress/corp/other/dep.md", `title: Dep
state: in-progress
owner: someone`, "# Dep\n")
	write(t, root, "open/corp/other/unique-elsewhere.md", `title: Unique
state: closed
deferred-from: "samw/ai/some-bookmark"`, "# Unique\n")
	write(t, root, "open/a/same-name.md", "title: A\nstate: open", "")
	write(t, root, "open/b/same-name.md", "title: B\nstate: open\ndepends-on: [\"[[same-name]]\"]", "")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func TestLoadReadsFrontmatterAndDirectories(t *testing.T) {
	tr := fixture(t)
	if len(tr.Issues) != 7 {
		t.Fatalf("got %d issues, want 7", len(tr.Issues))
	}
	epic := tr.Issue("corp/ci/epic")
	if epic.Project != "corp" || epic.Component != "ci" || epic.Priority != "high" || epic.Effort != "large" {
		t.Errorf("epic = %+v", epic)
	}
	if epic.Created != "2026-10-01" || epic.Metadata["session-id"] != "abc" {
		t.Errorf("created %q, metadata %v", epic.Created, epic.Metadata)
	}
	if child := tr.Issue("child-one"); child.Effort != "medium" {
		t.Errorf("a missing effort is %q, want the default medium", child.Effort)
	}
	if closed := tr.Issue("child-two"); closed.Resolution != "completed" {
		t.Errorf("a closed issue with no resolution has %q, want completed", closed.Resolution)
	}
}

func TestLoadReportsAStateThatDoesNotMatchTheDirectory(t *testing.T) {
	issue := fixture(t).Issue("unique-elsewhere")
	if issue.State != "open" || len(issue.Problems) != 1 {
		t.Errorf("state %q, problems %v: want the directory state and one problem", issue.State, issue.Problems)
	}
}

func TestResolve(t *testing.T) {
	tr := fixture(t)
	for _, tc := range []struct{ in, want string }{
		{"corp/ci/epic", "corp/ci/epic"},
		{"epic", "corp/ci/epic"},
		{"[[epic#Summary|the epic]]", "corp/ci/epic"},
		{"issues/open/corp/ci/epic.md", "corp/ci/epic"},
		{"a/same-name", "a/same-name"},
		{"same-name", ""},
		{"nothing", ""},
		{"corp/nothing/epic", ""},
	} {
		got := ""
		if issue := tr.Resolve(tc.in); issue != nil {
			got = issue.Name
		}
		if got != tc.want {
			t.Errorf("Resolve(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLinksBecomeFullNamesAndEdges(t *testing.T) {
	tr := fixture(t)
	child := tr.Issue("child-one")
	if child.Parent != "corp/ci/epic" || !slices.Equal(child.DependsOn, []string{"corp/other/dep"}) {
		t.Errorf("parent %q, depends-on %v", child.Parent, child.DependsOn)
	}
	if b := tr.Issue("b/same-name"); !slices.Equal(b.Missing, []string{"same-name"}) {
		t.Errorf("an ambiguous dependency gives missing %v, want [same-name]", b.Missing)
	}
	if u := tr.Issue("unique-elsewhere"); u.DeferredFrom != "samw/ai/some-bookmark" || len(u.Missing) != 0 {
		t.Errorf("a bookmark in deferred-from gives %q, missing %v", u.DeferredFrom, u.Missing)
	}
	want := map[Edge]bool{
		{From: "corp/ci/epic", To: "corp/ci/child-one", Kind: EdgeParent}:                 true,
		{From: "corp/ci/epic", To: "corp/ci/child-two", Kind: EdgeParent}:                 true,
		{From: "corp/other/dep", To: "corp/ci/child-one", Kind: EdgeDependsOn}:            true,
		{From: "corp/ci/child-one", To: "corp/other/unique-elsewhere", Kind: EdgeMention}: true,
	}
	for _, e := range tr.Edges {
		if !want[e] {
			t.Errorf("unexpected edge %+v", e)
		}
		delete(want, e)
	}
	for e := range want {
		t.Errorf("missing edge %+v", e)
	}
}

func TestMentionsSkipCodeAndRepeatStructure(t *testing.T) {
	tr := fixture(t)
	if got := tr.Issue("epic").Mentions; !slices.Equal(got, []string{"corp/ci/child-one"}) {
		t.Errorf("epic mentions %v; a code span must not count", got)
	}
	if got := tr.Issue("child-one").Mentions; !slices.Equal(got, []string{"corp/other/dep", "corp/other/unique-elsewhere"}) {
		t.Errorf("child mentions %v; a fenced block must not count", got)
	}
}

func TestAvailabilityMatchesSisyphusGraph(t *testing.T) {
	tr := fixture(t)
	for name, want := range map[string]struct{ available, blocked bool }{
		"epic":             {false, false}, // waits on child-one, which is open
		"child-one":        {false, true},  // depends on dep, which is in progress
		"child-two":        {false, false}, // closed
		"dep":              {true, false},
		"unique-elsewhere": {true, false},
		"b/same-name":      {true, false}, // a dependency that names no issue does not block
	} {
		issue := tr.Issue(name)
		if issue.Available != want.available || issue.Blocked != want.blocked {
			t.Errorf("%s: available %v blocked %v, want %v %v", name, issue.Available, issue.Blocked, want.available, want.blocked)
		}
	}
}

func TestTasksAreCountedOutsideCode(t *testing.T) {
	child := fixture(t).Issue("child-one")
	if child.Tasks != 2 || child.TasksDone != 1 {
		t.Errorf("tasks %d/%d, want 1/2", child.TasksDone, child.Tasks)
	}
}

func TestSignatureChangesWhenAFileChanges(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/p/one.md", "title: One", "")
	before, _ := Signature(root)
	write(t, root, "open/p/two.md", "title: Two", "")
	after, _ := Signature(root)
	if before == after {
		t.Error("the signature did not change when a file was added")
	}
}

func TestSectionsMarkTemplatePlaceholdersEmpty(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/p/issue.md", "title: Issue", "# Issue\n\n"+template)
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sections := NewRenderer("notes").Sections(tr, tr.Issue("issue"))
	if len(sections) != 3 {
		t.Fatalf("got %d sections, want 3: %+v", len(sections), sections)
	}
	for _, s := range sections {
		if !s.Empty {
			t.Errorf("section %q holds only placeholders, but is not empty: %q", s.Heading, s.HTML)
		}
	}
	if len(tr.Issue("issue").Mentions) != 0 {
		t.Error("a wikilink in a code span of the template counts as a mention")
	}
}

func TestRenderRewritesWikilinks(t *testing.T) {
	tr := fixture(t)
	html := NewRenderer("notes").Render(tr, "See [[epic]], [[corp/other/dep|the dep]], [[some note#Part]], and `[[epic]]`.")
	for _, want := range []string{
		`<a class="wikilink wikilink-issue" href="#/issue/corp/ci/epic" title="corp/ci/epic · open">The epic</a>`,
		`>the dep</a>`,
		`<a class="wikilink wikilink-note" href="obsidian://open?vault=notes&amp;file=some+note%23Part">some note › Part</a>`,
		`<code>[[epic]]</code>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML lacks %s:\n%s", want, html)
		}
	}
}

func TestRenderDoesNotPassRawHTML(t *testing.T) {
	html := NewRenderer("notes").Render(fixture(t), "<script>alert(1)</script>\n\n[x](javascript:alert(1))")
	if strings.Contains(html, "<script>") || strings.Contains(html, "javascript:") {
		t.Errorf("raw HTML or a script URL reached the output: %s", html)
	}
}

func TestRenderCallout(t *testing.T) {
	html := NewRenderer("notes").Render(fixture(t), "> [!warning] Careful\n> Body text.")
	if !strings.Contains(html, `<blockquote class="callout callout-warning"><p class="callout-title">Careful</p>`) {
		t.Errorf("callout not rendered: %s", html)
	}
}

func TestResolveFindsAnIssueAsSisyphusDoes(t *testing.T) {
	tr := fixture(t)
	for in, want := range map[string]string{
		"ci/epic":                     "corp/ci/epic",
		"EPIC":                        "corp/ci/epic",
		"issues/open/corp/ci/epic.md": "corp/ci/epic",
		"same-name":                   "",
	} {
		got := ""
		if issue := tr.Resolve(in); issue != nil {
			got = issue.Name
		}
		if got != want {
			t.Errorf("Resolve(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadReportsTheFrontmatterProblemsOfSisyphusLint(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/fix-login-bug.md", "title: Fix\nstate: open\nmetadata: {note: \"a\"", "# Fix\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}

	issue := tr.Issue("fix-login-bug")

	if len(issue.Problems) != 1 || issue.Problems[0] != "the value of 'metadata' opens a map with '{' and does not close it with '}'" {
		t.Errorf("problems: %q", issue.Problems)
	}
}
