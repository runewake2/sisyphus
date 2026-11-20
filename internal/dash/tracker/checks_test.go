package tracker

import (
	"slices"
	"strings"
	"testing"
)

func TestAnIssueCountsItsChecksAndReportsBadLines(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open\npriority: high\neffort: small", "# Fix\n\n## Acceptance criteria\n\n"+
		"- [x] It builds.\n  check: `go build ./...`\n"+
		"- [ ] The tests pass.\n  check: `go test ./...`\n"+
		"- [ ] A human checks it.\n"+
		"check: `true`\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	issue := tr.Issue("web/fix")

	if issue.Checks != 2 || issue.ChecksDone != 1 || issue.Tasks != 3 {
		t.Errorf("checks %d/%d, tasks %d", issue.ChecksDone, issue.Checks, issue.Tasks)
	}
	if got := issue.Criteria()[1]; got.Line != 14 || got.Command != "go test ./..." {
		t.Errorf("got %+v", got)
	}
	if len(issue.Problems) != 1 || !strings.HasPrefix(issue.Problems[0], "line 17: the check: line is not indented") {
		t.Errorf("problems: %v", issue.Problems)
	}
}

func TestCheckLinesRenderAsCommands(t *testing.T) {
	tr, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	issue := &Issue{body: "## Acceptance criteria\n\n- [ ] Tight.\n  check: `go test ./...`\n- [ ] Loose.\n\n  check: `echo \"<x>\"`\n\n## Notes\n\ncheck: `not a criterion`\n"}

	sections := NewRenderer("notes").Sections(tr, issue)

	criteria := sections[0].HTML
	if strings.Count(criteria, `<span class="check-line"`) != 2 {
		t.Errorf("criteria: %s", criteria)
	}
	if !strings.Contains(criteria, `check <code>echo &quot;&lt;x&gt;&quot;</code></span></p>`) {
		t.Errorf("the command is not escaped: %s", criteria)
	}
	if strings.Contains(sections[1].HTML, "check-line") {
		t.Errorf("notes: %s", sections[1].HTML)
	}
}

func TestAScriptCheckCountsAsACheck(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open\npriority: high\neffort: small", "# Fix\n\n## Acceptance criteria\n\n"+
		"- [x] It restarts.\n  check: [[#restart]]\n\n## Checks\n\n### restart\n\n```sh\ntrue\n```\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	issue := tr.Issue("web/fix")

	if issue.Checks != 1 || issue.ChecksDone != 1 || len(issue.Problems) != 0 {
		t.Errorf("checks %d/%d, problems %v", issue.ChecksDone, issue.Checks, issue.Problems)
	}
	if s := issue.Scripts(); len(s) != 1 || s[0].Line != 17 {
		t.Errorf("scripts: %+v", s)
	}
}

func TestAScriptLinkRendersAsAButton(t *testing.T) {
	tr, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	issue := &Issue{body: "## Acceptance criteria\n\n- [ ] It restarts.\n  check: [[#restart]]\n\n## Checks\n\n### restart\n\n```sh\ntrue\n```\n"}

	sections := NewRenderer("notes").Sections(tr, issue)

	if !strings.Contains(sections[0].HTML, `<button type="button" class="check-script" data-script="restart">#restart</button>`) {
		t.Errorf("criteria: %s", sections[0].HTML)
	}
	if !strings.Contains(sections[1].HTML, `id="restart"`) || !strings.Contains(sections[1].HTML, `class="language-sh"`) {
		t.Errorf("checks: %s", sections[1].HTML)
	}
}

func TestAnIssueCountsFailingChecksAndLeavesOutCancelledOnes(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open\npriority: high\neffort: small", "# Fix\n\n## Acceptance criteria\n\n"+
		"- [ ] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-20]\n  check: `go build`\n"+
		"- [-] It was dropped.\n  check: `true`\n"+
		"- [ ] It never ran.\n  check: `true`\n"+
		"- [x] It passes. [last-run:: 2026-11-20] ✅ 2026-11-01\n  check: `true`\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	issue := tr.Issue("web/fix")

	if issue.Checks != 3 || issue.ChecksDone != 1 || issue.ChecksFailing != 1 || issue.Tasks != 3 || issue.TasksDone != 1 {
		t.Errorf("checks %d/%d, failing %d, tasks %d/%d", issue.ChecksDone, issue.Checks, issue.ChecksFailing, issue.TasksDone, issue.Tasks)
	}
}

func TestStatusesAndResultsRenderInTheCriteria(t *testing.T) {
	tr, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	issue := &Issue{body: "## Acceptance criteria\n\n" +
		"- [/] It builds. [failed:: 2026-11-20] [last-run:: 2026-11-21]\n  check: `go build`\n" +
		"- [-] It was dropped.\n" +
		"- [x] It writes `[failed:: 2026-01-01]`. [last-run:: 2026-11-21] ✅ 2026-11-19\n\n## Notes\n\n- [/] A note task.\n"}

	sections := NewRenderer("notes").Sections(tr, issue)
	html := sections[0].HTML

	for _, want := range []string{
		`<li><span class="task-box" data-task="/" title="In progress"></span> It builds.`,
		`<span class="result result-failed" title="The check fails since this date">failing since 2026-11-20</span>`,
		`<span class="result result-run" title="sisyphus run-checks last ran the check on this date">last run 2026-11-21</span>`,
		`<li><span class="task-box" data-task="-" title="Cancelled"></span> It was dropped.`,
		`<code>[failed:: 2026-01-01]</code>`,
		`<span class="result result-done" title="✅ Done, or passing since this date">✓ 2026-11-19</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("criteria: no %s in %s", want, html)
		}
	}
	if !strings.Contains(sections[1].HTML, `data-task="/"`) {
		t.Errorf("notes: %s", sections[1].HTML)
	}
}

func TestATrackerWithoutLinksHasNoNullEdges(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open\npriority: high\neffort: small", "# Fix\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Edges == nil {
		t.Error("edges is nil, so the JSON has null")
	}
}

func TestReadChecksGivesFileLinesStatusesAndProblems(t *testing.T) {
	body := []string{
		"## Acceptance criteria", "",
		"- [x] It passes. ✅ 2026-11-01 [last-run:: 2026-11-02]", "  check: `true`",
		"- [/] It runs. [failed:: 2026-11-02]", "  check: [[#second]]",
		"- [-] It was dropped.",
		"- [ ] It is checked by hand.", "  check: [[#missing]]",
		"", "## Checks", "",
		"### second", "", "```sh", "true", "false", "```",
		"### first", "", "```nu", "true", "```",
	}

	criteria, scripts, problems := readChecks(body, 10)

	want := []Criterion{
		{Text: "It passes.", Done: true, Status: "done", Command: "true", Line: 12, PassingSince: "2026-11-01", LastRun: "2026-11-02"},
		{Text: "It runs.", Status: "in-progress", Script: "second", Line: 14, FailingSince: "2026-11-02"},
		{Text: "It was dropped.", Status: "cancelled", Line: 16},
		{Text: "It is checked by hand.", Status: "todo", Script: "missing", Line: 17},
	}
	if !slices.Equal(want, criteria) {
		t.Errorf("criteria:\n%+v\nwant\n%+v", criteria, want)
	}
	if want := []Script{{Name: "second", Language: "sh", Lines: 2, Line: 22}, {Name: "first", Language: "nu", Lines: 1, Line: 28}}; !slices.Equal(want, scripts) {
		t.Errorf("scripts: %+v", scripts)
	}
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "line 18: the check [[#missing]] names no script") {
		t.Errorf("problems: %q", problems)
	}
}
