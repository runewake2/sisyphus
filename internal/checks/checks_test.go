package checks

import (
	"slices"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

func equal[T comparable](t *testing.T, want, got T) {
	t.Helper()
	if want != got {
		t.Errorf("want %#v, got %#v", want, got)
	}
}

func equalSlices[T comparable](t *testing.T, want, got []T) {
	t.Helper()
	if !slices.Equal(want, got) {
		t.Errorf("want %#v, got %#v", want, got)
	}
}

func isTrue(t *testing.T, condition bool, message string) {
	t.Helper()
	if !condition {
		t.Error(message)
	}
}

func TestParseCriteriaReadsItemsAndChecks(t *testing.T) {
	body := markdown.SplitLines("# Fix\n\n## Acceptance criteria\n\n" +
		"- [ ] The tests pass.\n" +
		"  check: `go test ./...`\n" +
		"- [x] A user can log in once.\n" +
		"* [X] The help has a backtick.\n" +
		"\n" +
		"    check: `` grep -q '`' help.txt ``\n" +
		"```\n" +
		"- [ ] An item in a code block.\n" +
		"```\n" +
		"\n## Notes\n\n- [ ] Not a criterion.\n  check: `false`\n")

	criteria, problems := ParseCriteria(body)

	equal(t, 0, len(problems))
	equal(t, 3, len(criteria))
	equal(t, "The tests pass.", criteria[0].Text)
	equal(t, "go test ./...", criteria[0].Command)
	equal(t, false, criteria[0].Done)
	equal(t, "", criteria[1].Command)
	equal(t, true, criteria[1].Done)
	equal(t, "grep -q '`' help.txt", criteria[2].Command)
}

func TestParseCriteriaReportsInvalidCheckLines(t *testing.T) {
	body := markdown.SplitLines("## Acceptance criteria\n\n" +
		"check: `true`\n" +
		"- [ ] One.\n" +
		"check: `true`\n" +
		"- [ ] Two.\n" +
		"  check: `true`\n" +
		"  check: `true`\n" +
		"- [ ] Three.\n" +
		"  check: true\n" +
		"- [ ] Four.\n" +
		"  check: `true` and more\n" +
		"- [ ] Five.\n" +
		"  check: `true\n" +
		"- [ ] Six.\n" +
		"  check: `  `\n")

	_, problems := ParseCriteria(body)

	var got []string
	for _, p := range problems {
		got = append(got, body[p.Line]+" | "+p.Message)
	}
	want := []string{
		"check: `true` | the check: line is not indented below a checkbox item such as \"- [ ] <condition>\"",
		"check: `true` | the check: line is not indented below a checkbox item such as \"- [ ] <condition>\"",
		"  check: `true` | the criterion has more than one check: line",
		"  check: true | the check: line has no command in backticks and no script link, for example check: `go test ./...` or check: [[#script-name]]",
		"  check: `true` and more | the check: line has text after the command; put only the command on the line",
		"  check: `true | the check: line has no closing `",
		"  check: `  ` | the check: line has an empty command",
	}
	equalSlices(t, want, got)
}

func TestCodeSpanSkipsALongerRunOfBackticks(t *testing.T) {
	command, err := CodeSpan("`echo ``x`` done`")
	equal(t, nil, err)
	equal(t, "echo ``x`` done", command)
}

func TestParseScriptsReadsEachScript(t *testing.T) {
	body := markdown.SplitLines("## Acceptance criteria\n\n- [ ] It holds.\n  check: [[#claims-survive-restart]]\n\n" +
		"## Checks\n\nThe scripts run in the workspace.\n\n### claims-survive-restart\n\n" +
		"````sh\nset -e\n```\nnot a fence end\n```\necho done\n````\n\n### second\n\n~~~python\nprint(1)\n~~~\n")

	criteria, scripts, problems := Parse(body)

	equal(t, 0, len(problems))
	equal(t, "claims-survive-restart", criteria[0].Script)
	s := scripts["claims-survive-restart"]
	equal(t, "sh", s.Language)
	equalSlices(t, []string{"set -e", "```", "not a fence end", "```", "echo done"}, s.Code)
	equal(t, "python", scripts["second"].Language)
}

func TestParseScriptsReportsInvalidScripts(t *testing.T) {
	body := markdown.SplitLines("## Acceptance criteria\n\n- [ ] One.\n  check: [[#missing]]\n\n## Checks\n\n" +
		"```sh\ntrue\n```\n" +
		"### Not Kebab\n\n```sh\ntrue\n```\n" +
		"### empty\n\ntext only\n" +
		"### two\n\n```sh\ntrue\n```\n```sh\ntrue\n```\n" +
		"### ruby-one\n\n```ruby\nputs 1\n```\n" +
		"### twice\n\n```sh\ntrue\n```\n### twice\n\n```sh\ntrue\n```\n" +
		"### open\n\n```sh\ntrue\n")

	_, _, problems := Parse(body)

	var got []string
	for _, p := range problems {
		got = append(got, p.Message)
	}
	want := []string{
		`the check [[#missing]] names no script: add a heading "### missing" with a code block to the Checks section`,
		`the code block in the Checks section is not below a "### <script-name>" heading`,
		`the script name "Not Kebab" is not lowercase kebab-case, for example claims-survive-restart`,
		`the script "empty" has no code block below its heading`,
		`the script "two" has more than one code block`,
		`the script "ruby-one" has the language "ruby": use sh, bash, nu, or python`,
		`the script name "twice" is used twice in the Checks section`,
		`the code block has no closing fence`,
	}
	equalSlices(t, want, got)
}

func TestCheckedLineRecordsEachResult(t *testing.T) {
	const today = "2026-11-21"
	tests := []struct {
		name, line string
		pass       bool
		want       string
	}{
		{"a first pass", "- [ ] It builds.", true, "- [x] It builds. [last-run:: 2026-11-21] ✅ 2026-11-21"},
		{"a first failure", "- [ ] It builds.", false, "- [ ] It builds. [failed:: 2026-11-21] [last-run:: 2026-11-21]"},
		{"a pass keeps its date", "- [x] It builds. [last-run:: 2026-11-20] ✅ 2026-11-01", true, "- [x] It builds. [last-run:: 2026-11-21] ✅ 2026-11-01"},
		{"a failure keeps its date", "- [ ] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-20]", false, "- [ ] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-21]"},
		{"a pass after a failure", "- [ ] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-20]", true, "- [x] It builds. [last-run:: 2026-11-21] ✅ 2026-11-21"},
		{"a failure after a pass", "- [x] It builds. [last-run:: 2026-11-20] ✅ 2026-11-01", false, "- [ ] It builds. [failed:: 2026-11-21] [last-run:: 2026-11-21]"},
		{"a hand tick without a date", "- [x] It builds.", true, "- [x] It builds. [last-run:: 2026-11-21] ✅ 2026-11-21"},
		{"in progress stays on a failure", "- [/] It builds.", false, "- [/] It builds. [failed:: 2026-11-21] [last-run:: 2026-11-21]"},
		{"in progress becomes done on a pass", "- [/] It builds.", true, "- [x] It builds. [last-run:: 2026-11-21] ✅ 2026-11-21"},
		{"other Tasks fields stay at the end", "  * [ ] It builds `fast`. ⏫ 📅 2026-12-01", true, "  * [x] It builds `fast`. [last-run:: 2026-11-21] ⏫ 📅 2026-12-01 ✅ 2026-11-21"},
		{"a field in inline code is text", "- [ ] It writes `[failed:: <date>]`.", true, "- [x] It writes `[failed:: <date>]`. [last-run:: 2026-11-21] ✅ 2026-11-21"},
		{"a done date with a variation selector", "- [x] It builds. ✅\ufe0f 2026-11-01", true, "- [x] It builds. [last-run:: 2026-11-21] ✅ 2026-11-01"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			equal(t, test.want, CheckedLine(test.line, test.pass, today))
		})
	}
}

func TestParseCriteriaReadsStatusesAndResults(t *testing.T) {
	criteria, problems := ParseCriteria(markdown.SplitLines("## Acceptance criteria\n\n" +
		"- [/] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-20] 📅 2026-12-01\n" +
		"- [-] It was dropped. ❌ 2026-11-03\n" +
		"- [x] It passes. [last-run:: 2026-11-20] ✅ 2026-11-01\n"))

	equal(t, 0, len(problems))
	equal(t, "It builds. 📅 2026-12-01", criteria[0].Text)
	equal(t, Results{FailingSince: "2026-11-02", LastRun: "2026-11-20"}, criteria[0].Results)
	equal(t, byte('/'), criteria[0].Status)
	isTrue(t, criteria[1].Cancelled(), "[-] is cancelled")
	equal(t, "It was dropped. ❌ 2026-11-03", criteria[1].Text)
	equal(t, Results{PassingSince: "2026-11-01", LastRun: "2026-11-20"}, criteria[2].Results)
	equal(t, "It passes.", criteria[2].Text)
}
