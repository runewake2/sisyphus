package main

import (
	"encoding/json"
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
		"  check: true | the check: line has no command in backticks, for example check: `go test ./...`",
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

	res := r.run("run-checks", "fix-login-bug")

	equal(t, 1, res.exit)
	contains(t, res.error, "$ true\n")
	contains(t, res.error, "Error: 1 of 2 checks failed.")
	contains(t, res.output, "exit code 3\n        broken\n")
	contains(t, res.output, "2 checks: 1 passed, 1 failed. 1 criterion has no check. 2 checkboxes changed in "+path+".")
	contains(t, r.read(path), "- [x] It passes.\n  check: `true`\n- [ ] It fails.\n  check: `echo broken >&2; exit 3`\n- [ ] A human checks it.\n")
}

func TestRunChecksWritesNothingWhenNoCheckboxChanges(t *testing.T) {
	r := newTestRepo(t)
	path := newIssueWithCriteria(r, "- [x] It passes.\n  check: `true`\n")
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

	contains(t, res.output, "1 checkbox would change, but --dry-run changed nothing.")
	equal(t, before, r.read(path))
}

func TestRunChecksListRunsNothing(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It runs.\n  check: `touch ran`\n- [ ] A human checks it.\n")

	res := r.mustRun("run-checks", "fix-login-bug", "--list")

	equal(t, "[ ] It runs.\n    check: touch ran\n1 check in issues/open/fix-login-bug.md. 1 criterion has no check.\n", res.output)
	equal(t, "", res.error)
	isTrue(t, !r.exists("ran"), "--list ran the check")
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
