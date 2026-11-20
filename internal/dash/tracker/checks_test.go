package tracker

import (
	"strings"
	"testing"
)

func TestParseCriteriaReadsItemsAndChecks(t *testing.T) {
	criteria, _, problems := parseChecks("# Fix\n\n## Acceptance criteria\n\n" +
		"- [ ] The tests pass.\n" +
		"  check: `go test ./...`\n" +
		"- [x] A user can log in once.\n" +
		"* [X] The help has a backtick.\n" +
		"\n" +
		"    check: `` grep -q '`' help.txt ``\n" +
		"```\n- [ ] An item in a code block.\n```\n" +
		"\n## Notes\n\n- [ ] Not a criterion.\n  check: `false`\n")

	if len(problems) != 0 {
		t.Errorf("problems: %v", problems)
	}
	want := []Criterion{
		{Text: "The tests pass.", Status: "todo", Command: "go test ./...", Line: 4},
		{Text: "A user can log in once.", Done: true, Status: "done", Line: 6},
		{Text: "The help has a backtick.", Done: true, Status: "done", Command: "grep -q '`' help.txt", Line: 7},
	}
	if len(criteria) != len(want) {
		t.Fatalf("got %+v", criteria)
	}
	for i := range want {
		if criteria[i] != want[i] {
			t.Errorf("criterion %d: got %+v, want %+v", i, criteria[i], want[i])
		}
	}
}

func TestParseCriteriaReportsTheProblemsOfSisyphusLint(t *testing.T) {
	body := "## Acceptance criteria\n\n" +
		"check: `true`\n" +
		"- [ ] Two.\n  check: `true`\n  check: `true`\n" +
		"- [ ] Three.\n  check: true\n" +
		"- [ ] Four.\n  check: `true` and more\n" +
		"- [ ] Five.\n  check: `true\n" +
		"- [ ] Six.\n  check: `  `\n"

	_, _, problems := parseChecks(body)

	want := []string{
		"the check: line is not indented below a checkbox item",
		"the criterion has more than one check: line",
		"the check: line has no command in backticks and no script link",
		"the check: line has text after the command",
		"the check: line has no closing `",
		"the check: line has an empty command",
	}
	if len(problems) != len(want) {
		t.Fatalf("got %+v", problems)
	}
	for i, w := range want {
		if !strings.HasPrefix(problems[i].problem, w) {
			t.Errorf("problem %d: got %q, want %q", i, problems[i].problem, w)
		}
	}
}

func TestAnIssueCountsItsChecksAndReportsBadLines(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open", "# Fix\n\n## Acceptance criteria\n\n"+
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
	if got := issue.Criteria()[1]; got.Line != 12 || got.Command != "go test ./..." {
		t.Errorf("got %+v", got)
	}
	if len(issue.Problems) != 1 || !strings.HasPrefix(issue.Problems[0], "line 15: the check: line is not indented") {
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

func TestParseScriptsMatchesSisyphus(t *testing.T) {
	body := "## Acceptance criteria\n\n- [ ] It holds.\n  check: [[#claims-survive-restart]]\n- [ ] Missing.\n  check: [[#missing]]\n\n" +
		"## Checks\n\n### claims-survive-restart\n\n````sh\nset -e\n```\nnot an end\n```\necho done\n````\n\n" +
		"### Not Kebab\n\n```sh\ntrue\n```\n### ruby-one\n\n```ruby\nputs 1\n```\n### empty\n\ntext\n"

	criteria, scripts, problems := parseChecks(body)

	if criteria[0].Script != "claims-survive-restart" || criteria[0].Command != "" {
		t.Errorf("criterion: %+v", criteria[0])
	}
	if len(scripts) != 3 || scripts[0] != (Script{Name: "claims-survive-restart", Language: "sh", Lines: 5, Line: 9}) || scripts[2].Language != "ruby" {
		t.Errorf("scripts: %+v", scripts)
	}
	want := []string{
		"the check [[#missing]] names no script",
		`the script name "Not Kebab" is not lowercase kebab-case`,
		`the script "ruby-one" has the language "ruby"`,
		`the script "empty" has no code block below its heading`,
	}
	if len(problems) != len(want) {
		t.Fatalf("problems: %+v", problems)
	}
	for i, w := range want {
		if !strings.HasPrefix(problems[i].problem, w) {
			t.Errorf("problem %d: got %q, want %q", i, problems[i].problem, w)
		}
	}
}

func TestAScriptCheckCountsAsACheck(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open", "# Fix\n\n## Acceptance criteria\n\n"+
		"- [x] It restarts.\n  check: [[#restart]]\n\n## Checks\n\n### restart\n\n```sh\ntrue\n```\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	issue := tr.Issue("web/fix")

	if issue.Checks != 1 || issue.ChecksDone != 1 || len(issue.Problems) != 0 {
		t.Errorf("checks %d/%d, problems %v", issue.ChecksDone, issue.Checks, issue.Problems)
	}
	if s := issue.Scripts(); len(s) != 1 || s[0].Line != 15 {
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

func TestParseCriteriaReadsStatusesAndResultsAsSisyphusWritesThem(t *testing.T) {
	criteria, _, problems := parseChecks("## Acceptance criteria\n\n" +
		"- [/] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-20] 📅 2026-12-01\n  check: `go build`\n" +
		"- [-] It was dropped. ❌ 2026-11-03\n  check: `true`\n" +
		"- [x] It writes `[failed:: <date>]`. [last-run:: 2026-11-20] ✅ 2026-11-01\n  check: `true`\n")

	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	want := []Criterion{
		{Text: "It builds. 📅 2026-12-01", Status: "in-progress", Command: "go build", Line: 2, FailingSince: "2026-11-02", LastRun: "2026-11-20"},
		{Text: "It was dropped. ❌ 2026-11-03", Status: "cancelled", Command: "true", Line: 4},
		{Text: "It writes `[failed:: <date>]`.", Done: true, Status: "done", Command: "true", Line: 6, PassingSince: "2026-11-01", LastRun: "2026-11-20"},
	}
	for i := range want {
		if criteria[i] != want[i] {
			t.Errorf("criterion %d: got %+v, want %+v", i, criteria[i], want[i])
		}
	}
}

func TestAnIssueCountsFailingChecksAndLeavesOutCancelledOnes(t *testing.T) {
	root := t.TempDir()
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open", "# Fix\n\n## Acceptance criteria\n\n"+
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
	write(t, root, "open/web/fix.md", "title: Fix\nstate: open", "# Fix\n")
	tr, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Edges == nil {
		t.Error("edges is nil, so the JSON has null")
	}
}
