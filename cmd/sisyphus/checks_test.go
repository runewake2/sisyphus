package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newIssueWithCriteria creates the issue fix-login-bug with criteria as its Acceptance criteria
// section, and returns the path of its file.
func newIssueWithCriteria(r *testRepo, criteria string) string {
	r.t.Helper()
	r.mustRun("new", "fix-login-bug")
	r.mustRun("edit", "--", "fix-login-bug", "acceptance criteria", criteria)
	return "issues/open/fix-login-bug.md"
}

func TestParseCriteriaReadsItemsAndChecks(t *testing.T) {
	body := splitLines("# Fix\n\n## Acceptance criteria\n\n" +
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

	criteria, problems := parseCriteria(body)

	equal(t, 0, len(problems))
	equal(t, 3, len(criteria))
	equal(t, "The tests pass.", criteria[0].text)
	equal(t, "go test ./...", criteria[0].command)
	equal(t, false, criteria[0].done)
	equal(t, "", criteria[1].command)
	equal(t, true, criteria[1].done)
	equal(t, "grep -q '`' help.txt", criteria[2].command)
}

func TestParseCriteriaReportsInvalidCheckLines(t *testing.T) {
	body := splitLines("## Acceptance criteria\n\n" +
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

	_, problems := parseCriteria(body)

	var got []string
	for _, p := range problems {
		got = append(got, body[p.line]+" | "+p.problem)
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
	command, err := codeSpan("`echo ``x`` done`")
	equal(t, nil, err)
	equal(t, "echo ``x`` done", command)
}

func TestRunChecksSetsEachCheckboxToItsResult(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithCriteria(r, "- [ ] It passes.\n  check: `true`\n"+
		"- [x] It fails.\n  check: `echo broken >&2; exit 3`\n"+
		"- [ ] A human checks it.\n")

	pinDate(t, "2026-11-19")

	res := r.run("run-checks", "fix-login-bug")

	equal(t, 1, res.exit)
	contains(t, res.error, "$ true\n")
	contains(t, res.error, "Error: 1 of 2 checks failed.")
	contains(t, res.output, " 2. fail")
	contains(t, res.output, "exit code 3\n            broken\n")
	contains(t, res.output, "2 checks: 1 passed, 1 failed. 1 criterion has no check. 2 criteria changed in "+path+".")
	contains(t, r.read(path), "- [x] It passes. [last-run:: 2026-11-19] ✅ 2026-11-19\n  check: `true`\n"+
		"- [ ] It fails. [failed:: 2026-11-19] [last-run:: 2026-11-19]\n  check: `echo broken >&2; exit 3`\n"+
		"- [ ] A human checks it.\n")
}

func TestRunChecksWritesNothingWhenARunOnTheSameDayHasTheSameResult(t *testing.T) {
	r := newTestRepo(t)
	pinDate(t, "2026-11-19")
	path := newIssueWithCriteria(r, "- [x] It passes. [last-run:: 2026-11-19] ✅ 2026-11-18\n  check: `true`\n")
	before := r.read(path)

	res := r.mustRun("run-checks", "fix-login-bug", "--json")

	var report checksReport
	equal(t, nil, json.Unmarshal([]byte(res.output), &report))
	equal(t, false, report.Written)
	equal(t, 0, report.Changed)
	equal(t, "pass", report.Checks[0].Status)
	equal(t, before, r.read(path))
}

func TestRunChecksDryRunChangesNothing(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithCriteria(r, "- [ ] It passes.\n  check: `true`\n")
	before := r.read(path)

	res := r.mustRun("run-checks", "fix-login-bug", "--dry-run")

	contains(t, res.output, "1 criterion would change, but --dry-run changed nothing.")
	equal(t, before, r.read(path))
}

func TestRunChecksListRunsNothing(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It runs.\n  check: `touch ran`\n- [ ] A human checks it.\n")

	res := r.mustRun("run-checks", "fix-login-bug", "--list")

	equal(t, " 1. [ ] It runs.\n      check: touch ran\n1 check in issues/open/fix-login-bug.md. 1 criterion has no check.\n", res.output)
	equal(t, "", res.error)
	isTrue(t, !r.exists("ran"), "--list ran the check")
}

func TestRunChecksListsTheManualCriteria(t *testing.T) {
	r := newTestRepo(t)
	pinDate(t, "2026-11-19")
	newIssueWithCriteria(r, "- [ ] It passes.\n  check: `true`\n"+
		"- [ ] A human reads the docs.\n"+
		"- [-] It is cancelled.\n"+
		"- [x] A human tried it. ✅ 2026-11-18\n"+
		"- [/] A human reviews the design.\n")

	res := r.mustRun("run-checks", "fix-login-bug")

	contains(t, res.output, "1 check: 1 passed, 0 failed. 3 criteria have no check. 1 cancelled criterion is skipped. "+
		"1 criterion changed in issues/open/fix-login-bug.md.\n"+
		"\nManual Checks Required:\n"+
		" 2. [ ] A human reads the docs.\n"+
		" 4. [x] A human tried it.\n"+
		" 5. [/] A human reviews the design.\n")
	isTrue(t, strings.HasSuffix(res.output, " 5. [/] A human reviews the design.\n"), "the manual criteria are not at the end:\n"+res.output)
}

func TestRunChecksListsNoManualCriteriaForASelection(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It passes.\n  check: [[#passes]]\n- [ ] A human checks it.\n")
	r.mustRun("edit", "fix-login-bug", "checks", "### passes\n\n```sh\ntrue\n```")

	for _, flags := range [][]string{{"--criterion", "1"}, {"--check", "passes"}, {"--list"}} {
		res := r.mustRun(append([]string{"run-checks", "fix-login-bug"}, flags...)...)
		isTrue(t, !strings.Contains(res.output, "Manual Checks Required"), strings.Join(flags, " ")+" printed the manual criteria:\n"+res.output)
	}
}

func TestRunChecksReportsTheManualCriteriaAsJSON(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It passes.\n  check: `true`\n- [-] It is cancelled.\n- [/] A human checks it.\n")

	res := r.mustRun("run-checks", "fix-login-bug", "--json")

	var report checksReport
	equal(t, nil, json.Unmarshal([]byte(res.output), &report))
	equalSlices(t, []manualCriterion{{Number: 3, Criterion: "A human checks it.", Line: report.ManualCriteria[0].Line, InProgress: true}}, report.ManualCriteria)
	isTrue(t, report.ManualCriteria[0].Line > 0, "the manual criterion has no line")
}

func TestRunChecksStopsACheckAtTheTimeout(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithCriteria(r, "- [x] It ends.\n  check: `sleep 30 & wait`\n")
	started := time.Now()

	res := r.run("run-checks", "fix-login-bug", "--timeout", "200ms", "--json")

	isTrue(t, time.Since(started) < 10*time.Second, "the child of the check was not stopped")
	equal(t, 1, res.exit)
	var report checksReport
	equal(t, nil, json.Unmarshal([]byte(res.output), &report))
	equal(t, "timeout", report.Checks[0].Status)
	contains(t, r.read(path), "- [ ] It ends.")
}

func TestRunChecksRunsInTheCheckDirectory(t *testing.T) {
	r := newTestRepo(t)
	r.write("work/marker", "")
	newIssueWithCriteria(r, "- [ ] The marker exists.\n  check: `test -f marker`\n")

	equal(t, 1, r.run("run-checks", "fix-login-bug", "--dry-run").exit)
	r.mustRun("run-checks", "fix-login-bug", "--dry-run", "--dir", r.pathOf("work"))
	r.mustRun("update", "fix-login-bug", "--metadata", checkDirKey+"=work")
	r.mustRun("run-checks", "fix-login-bug", "--dry-run")

	res := r.run("run-checks", "fix-login-bug", "--dir", r.pathOf("nowhere"))
	contains(t, res.error, "does not exist")
}

func TestRunChecksKeepsAnEditThatHappensWhileTheChecksRun(t *testing.T) {
	r := newTestRepo(t)
	path := "issues/open/fix-login-bug.md"
	newIssueWithCriteria(r, "- [ ] The edit happens.\n  check: `cp edited.md "+path+"`\n")
	edited := strings.Replace(r.read(path), "## Summary\n", "## Summary\n\nAn edit while the checks run.\n", 1)
	r.write("edited.md", edited)

	r.mustRun("run-checks", "fix-login-bug")

	content := r.read(path)
	contains(t, content, "An edit while the checks run.")
	contains(t, content, "- [x] The edit happens.")
}

func TestRunChecksRefusesAnInvalidCheckLine(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It passes.\n  check: true\n")

	res := r.run("run-checks", "fix-login-bug")

	equal(t, 1, res.exit)
	contains(t, res.error, "issues/open/fix-login-bug.md:")
	contains(t, res.error, "has no command in backticks")
}

func TestLintReportsAnInvalidCheckLine(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithCriteria(r, "- [ ] It passes.\ncheck: `true`\n")
	line := 0
	for i, text := range splitLines(r.read(path)) {
		if text == "check: `true`" {
			line = i + 1
		}
	}

	res := r.run("lint")

	equal(t, 1, res.exit)
	contains(t, res.output, path+":"+itoa(line)+": the check: line is not indented below a checkbox item")
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// newIssueWithScripts creates fix-login-bug with criteria and a Checks section that holds scripts.
func newIssueWithScripts(r *testRepo, criteria, scripts string) string {
	r.t.Helper()
	path := newIssueWithCriteria(r, criteria)
	r.mustRun("edit", "--", "fix-login-bug", "checks", scripts)
	return path
}

func TestParseScriptsReadsEachScript(t *testing.T) {
	body := splitLines("## Acceptance criteria\n\n- [ ] It holds.\n  check: [[#claims-survive-restart]]\n\n" +
		"## Checks\n\nThe scripts run in the workspace.\n\n### claims-survive-restart\n\n" +
		"````sh\nset -e\n```\nnot a fence end\n```\necho done\n````\n\n### second\n\n~~~python\nprint(1)\n~~~\n")

	criteria, scripts, problems := parseChecks(body)

	equal(t, 0, len(problems))
	equal(t, "claims-survive-restart", criteria[0].script)
	s := scripts["claims-survive-restart"]
	equal(t, "sh", s.language)
	equalSlices(t, []string{"set -e", "```", "not a fence end", "```", "echo done"}, s.code)
	equal(t, "python", scripts["second"].language)
}

func TestParseScriptsReportsInvalidScripts(t *testing.T) {
	body := splitLines("## Acceptance criteria\n\n- [ ] One.\n  check: [[#missing]]\n\n## Checks\n\n" +
		"```sh\ntrue\n```\n" +
		"### Not Kebab\n\n```sh\ntrue\n```\n" +
		"### empty\n\ntext only\n" +
		"### two\n\n```sh\ntrue\n```\n```sh\ntrue\n```\n" +
		"### ruby-one\n\n```ruby\nputs 1\n```\n" +
		"### twice\n\n```sh\ntrue\n```\n### twice\n\n```sh\ntrue\n```\n" +
		"### open\n\n```sh\ntrue\n")

	_, _, problems := parseChecks(body)

	var got []string
	for _, p := range problems {
		got = append(got, p.problem)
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

func TestOutsideCodeFencesFollowsCommonMark(t *testing.T) {
	lines := splitLines("a\n````md\n```\nb\n```\n````\nc\n~~~\n```\n~~~~\nd\n``` x ` y\ne\n")

	var outside []string
	for _, i := range outsideCodeFences(lines) {
		outside = append(outside, lines[i])
	}

	equalSlices(t, []string{"a", "c", "d", "``` x ` y", "e"}, outside)
}

func TestRunChecksRunsAScriptWithItsInterpreter(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithScripts(r, "- [ ] The script runs.\n  check: [[#writes-a-marker]]\n",
		"### writes-a-marker\n\n```sh\nset -e\nprintf '%s' \"$0\" > interpreter-arg\ntouch marker\n```")

	res := r.mustRun("run-checks", "fix-login-bug")

	contains(t, res.output, " 1. pass")
	contains(t, res.output, "[[#writes-a-marker]] (sh, 3 lines)")
	isTrue(t, r.exists("marker"), "the script did not run in the repo root")
	isTrue(t, !strings.Contains(r.read("interpreter-arg"), r.root), "the script file is in the repo")
	contains(t, r.read(path), "- [x] The script runs.")
}

func TestRunChecksSelectsByCriterionAndByScript(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithScripts(r, "- [x] One fails.\n  check: `false`\n"+
		"- [ ] A human checks it.\n"+
		"- [ ] Three passes.\n  check: `true`\n"+
		"- [ ] Four runs a script.\n  check: [[#four]]\n",
		"### four\n\n```sh\ntrue\n```\n\n### alone\n\n```sh\ntouch alone-ran\n```")

	r.mustRun("run-checks", "fix-login-bug", "--criterion", "3")
	content := r.read(path)
	contains(t, content, "- [x] One fails.")
	contains(t, content, "- [x] Three passes.")
	contains(t, content, "- [ ] Four runs a script.")

	res := r.mustRun("run-checks", "fix-login-bug", "--check", "four", "--check", "alone")
	contains(t, res.output, " 4. pass")
	contains(t, res.output, " -. pass")
	isTrue(t, r.exists("alone-ran"), "the script that no criterion names did not run")
	contains(t, r.read(path), "- [x] Four runs a script.")
	contains(t, r.read(path), "- [x] One fails.")

	equal(t, 1, r.run("run-checks", "fix-login-bug", "--criterion", "1").exit)
	contains(t, r.read(path), "- [ ] One fails.")

	contains(t, r.run("run-checks", "fix-login-bug", "--criterion", "2").error, "--criterion 2 has no check")
	contains(t, r.run("run-checks", "fix-login-bug", "--criterion", "9").error, "--criterion 9 does not exist")
	contains(t, r.run("run-checks", "fix-login-bug", "--check", "nope").error, "Its scripts are: alone, four.")
}

func TestRunChecksListsTheCodeOfScriptsWithVerbose(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithScripts(r, "- [ ] It runs.\n  check: [[#marker]]\n", "### marker\n\n```bash\ntouch marker\n```")

	res := r.mustRun("run-checks", "fix-login-bug", "--list", "--verbose")

	equal(t, " 1. [ ] It runs.\n      check: [[#marker]] (bash, 1 line)\n        touch marker\n1 check in issues/open/fix-login-bug.md.\n", res.output)
	isTrue(t, !r.exists("marker"), "--list ran the script")
	contains(t, r.run("run-checks", "fix-login-bug", "--verbose").error, "needs --list")
}

func TestEditCreatesTheChecksSection(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")
	r.write("issues/open/fix-login-bug.md", strings.Replace(r.read("issues/open/fix-login-bug.md"), "## Checks\n", "## Removed\n", 1))

	r.mustRun("edit", "fix-login-bug", "checks", "### marker\n\n```sh\ntrue\n```")

	content := r.read("issues/open/fix-login-bug.md")
	isTrue(t, strings.HasPrefix(strings.SplitN(content, "\n---\n", 2)[1], "\n# "), "the blank line after the frontmatter is gone")
	isTrue(t, strings.HasSuffix(content, "\n\n## Checks\n\n### marker\n\n```sh\ntrue\n```\n\n"), content)
}

func TestLintReportsScriptProblems(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithScripts(r, "- [ ] It runs.\n  check: [[#marker]]\n", "### marker\n\n```ruby\nputs 1\n```")

	res := r.run("lint")

	contains(t, res.output, `the script "marker" has the language "ruby"`)
}

// pinDate makes run-checks write date, until the test ends.
func pinDate(t *testing.T, date string) {
	t.Helper()
	previous := checkDate
	checkDate = func() string { return date }
	t.Cleanup(func() { checkDate = previous })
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
			equal(t, test.want, checkedLine(test.line, test.pass, today))
		})
	}
}

func TestParseCriteriaReadsStatusesAndResults(t *testing.T) {
	criteria, problems := parseCriteria(splitLines("## Acceptance criteria\n\n" +
		"- [/] It builds. [failed:: 2026-11-02] [last-run:: 2026-11-20] 📅 2026-12-01\n" +
		"- [-] It was dropped. ❌ 2026-11-03\n" +
		"- [x] It passes. [last-run:: 2026-11-20] ✅ 2026-11-01\n"))

	equal(t, 0, len(problems))
	equal(t, "It builds. 📅 2026-12-01", criteria[0].text)
	equal(t, resultFields{failingSince: "2026-11-02", lastRun: "2026-11-20"}, criteria[0].results)
	equal(t, byte('/'), criteria[0].status)
	isTrue(t, criteria[1].cancelled(), "[-] is cancelled")
	equal(t, "It was dropped. ❌ 2026-11-03", criteria[1].text)
	equal(t, resultFields{passingSince: "2026-11-01", lastRun: "2026-11-20"}, criteria[2].results)
	equal(t, "It passes.", criteria[2].text)
}

func TestRunChecksSkipsCancelledCriteria(t *testing.T) {
	r := newTestRepo(t)
	pinDate(t, "2026-11-19")
	path := newIssueWithCriteria(r, "- [-] It was dropped. ❌ 2026-11-03\n  check: `touch dropped-ran`\n- [ ] It runs.\n  check: `true`\n")

	res := r.mustRun("run-checks", "fix-login-bug")

	isTrue(t, !r.exists("dropped-ran"), "the cancelled criterion ran")
	contains(t, res.output, "1 check: 1 passed, 0 failed. 1 cancelled criterion is skipped.")
	contains(t, r.read(path), "- [-] It was dropped. ❌ 2026-11-03\n")
	contains(t, r.run("run-checks", "fix-login-bug", "--criterion", "1").error, "--criterion 1 is cancelled")
}

func TestRunChecksListShowsTheResultsOfTheLastRun(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [/] It runs. [failed:: 2026-11-02] [last-run:: 2026-11-20]\n  check: `true`\n")

	res := r.mustRun("run-checks", "fix-login-bug", "--list", "--json")

	var report checksReport
	equal(t, nil, json.Unmarshal([]byte(res.output), &report))
	c := report.Checks[0]
	equal(t, "It runs.", c.Criterion)
	isTrue(t, c.InProgress, "in-progress")
	equal(t, "2026-11-02", c.FailingSince)
	equal(t, "2026-11-20", c.LastRun)
	contains(t, r.mustRun("run-checks", "fix-login-bug", "--list").output, " 1. [/] It runs.\n      check: true\n      failing since 2026-11-02, last run 2026-11-20\n")
}

// fakeLookPath finds only the programs in installed: a name on PATH, or a full path.
func fakeLookPath(installed map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		if path, ok := installed[name]; ok {
			return path, nil
		}
		return "", exec.ErrNotFound
	}
}

func TestFindInterpreterUsesTheProgramOnPath(t *testing.T) {
	lookPath := fakeLookPath(map[string]string{"sh": "/bin/sh", "python": "/usr/bin/python"})

	argv, err := findInterpreter("sh", "linux", lookPath)
	equal(t, nil, err)
	equalSlices(t, []string{"/bin/sh"}, argv)
	argv, err = findInterpreter("python", "linux", lookPath)
	equal(t, nil, err)
	equalSlices(t, []string{"/usr/bin/python"}, argv)
	_, err = findInterpreter("nu", "linux", lookPath)
	contains(t, err.Error(), "The interpreter nu of the language nu is not installed.")
}

func TestFindInterpreterOnWindowsPrefersThePyLauncher(t *testing.T) {
	lookPath := fakeLookPath(map[string]string{"py": `C:\Windows\py.exe`, "python3": `C:\Python312\python3.exe`})

	argv, err := findInterpreter("python", "windows", lookPath)

	equal(t, nil, err)
	equalSlices(t, []string{`C:\Windows\py.exe`, "-3"}, argv)
}

func TestFindInterpreterOnWindowsSkipsTheStoreAliasAndWSL(t *testing.T) {
	lookPath := fakeLookPath(map[string]string{
		"python3": `C:\Users\alice\AppData\Local\Microsoft\WindowsApps\python3.exe`,
		"python":  `C:\Python312\python.exe`,
		"bash":    `C:\Windows\System32\bash.exe`,
	})

	argv, err := findInterpreter("python", "windows", lookPath)
	equal(t, nil, err)
	equalSlices(t, []string{`C:\Python312\python.exe`}, argv)
	_, err = findInterpreter("bash", "windows", lookPath)
	contains(t, err.Error(), "Install Git for Windows")
}

func TestFindInterpreterOnWindowsFindsTheShellOfGit(t *testing.T) {
	for _, git := range []string{"cmd", "bin", filepath.Join("mingw64", "bin")} {
		root := "Git"
		sh := filepath.Join(root, "usr", "bin", "sh.exe")
		lookPath := fakeLookPath(map[string]string{"git": filepath.Join(root, git, "git.exe"), sh: sh})

		argv, err := findInterpreter("sh", "windows", lookPath)

		equal(t, nil, err)
		equalSlices(t, []string{sh}, argv)
	}
}

func TestFindInterpreterOnWindowsWithoutShTellsHowToInstallIt(t *testing.T) {
	_, err := findInterpreter("sh", "windows", fakeLookPath(nil))

	contains(t, err.Error(), "The interpreter sh of the language sh is not installed. Install Git for Windows, which has it.")
}
