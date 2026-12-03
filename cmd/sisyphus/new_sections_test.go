package main

import (
	"strings"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

func section(t *testing.T, r *testRepo, path, heading string) string {
	t.Helper()
	lines, ok := markdown.Section(r.frontmatter(path).Body, heading)
	isTrue(t, ok, "the issue has the section "+heading)
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func TestNewFillsEverySectionFromItsFlag(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "fix-tab-parser", "--tags", "bug",
		"--summary", "Make the parser reject a tab.",
		"--context", "A tab breaks the table.",
		"--criteria", "The parser rejects a tab.\ncheck: `go test -run TestTab ./parser/`",
		"--criteria", "The docs tell about it.",
		"--out-of-scope", "- Spaces.",
		"--notes", "2026-12-03: found in review.")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	path := "issues/open/fix-tab-parser.md"
	equal(t, "Make the parser reject a tab.", section(t, r, path, "Summary"))
	equal(t, "A tab breaks the table.", section(t, r, path, "Context"))
	equal(t, "- [ ] The parser rejects a tab.\n  check: `go test -run TestTab ./parser/`\n- [ ] The docs tell about it.", section(t, r, path, "Acceptance criteria"))
	equal(t, "- Spaces.", section(t, r, path, "Out of scope"))
	equal(t, "2026-12-03: found in review.", section(t, r, path, "Notes"))
}

func TestNewMakesACompletedIssueWithCheckedCriteriaAndAResolution(t *testing.T) {
	r := newTestRepo(t)

	res := r.run(complete("new", "fixed-tab-parser", "--state", "closed", "--owner", "alice", "-m", "The parser rejects a tab.")...)

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	path := "issues/closed/fixed-tab-parser.md"
	equal(t, "- [x] It works.", section(t, r, path, "Acceptance criteria"))
	equal(t, "The parser rejects a tab.", section(t, r, path, "Resolution"))
}

func TestNewLeavesTheCriteriaOfAnAbandonedIssueUnchecked(t *testing.T) {
	r := newTestRepo(t)

	r.mustRun(complete("new", "dropped-work", "--state", "closed", "--resolution", "abandoned", "-m", "Not needed.")...)

	equal(t, "- [ ] It works.", section(t, r, "issues/closed/dropped-work.md", "Acceptance criteria"))
}

func TestNewRefusesAMessageForAnIssueThatIsNotClosed(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "open-work", "-m", "Done.")

	equal(t, 1, res.exit)
	contains(t, res.error, "--message is the text of the Resolution section, so it needs --state closed.")
}

func TestNewWarnsAboutNoTagsAndTemplateText(t *testing.T) {
	r := newTestRepo(t)

	res := r.mustRun("new", "bare-issue", "--context", "Background.")

	contains(t, res.error, "Issue 'bare-issue' has no tags. Give --tags, for example --tags bug or --tags feature.")
	contains(t, res.error, "Issue 'bare-issue' has only template text in: Summary, Acceptance criteria. Give --summary, --criteria, or fill each section later with: sisyphus edit bare-issue <section>")
}

func TestNewStartsTheIssueWithStart(t *testing.T) {
	r := newTestRepo(t)

	res := r.mustRun(complete("new", "quick-fix", "--start", "--owner", "alice", "--bookmark", "ai/quick-fix")...)

	equal(t, "issues/in-progress/quick-fix.md", strings.TrimSpace(res.output))
	equal(t, "alice", r.frontmatter("issues/in-progress/quick-fix.md").Get("owner"))
}

func TestNewRefusesStartWithAnotherState(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "quick-fix", "--start", "--state", "closed")

	equal(t, 1, res.exit)
	contains(t, res.error, "--start makes an issue in progress, so it cannot be used with --state closed.")
}

func TestNewReadsTheBodyFromAFile(t *testing.T) {
	r := newTestRepo(t)
	r.write("body.md", "## Summary\n\nFrom a file.\n\n## Acceptance criteria\n\n- [ ] It works.\n")

	res := r.run("new", "body-issue", "--title", "Body issue", "--tags", "bug", "--body", r.pathOf("body.md"))

	equal(t, 0, res.exit)
	equal(t, "\n# Body issue\n\n## Summary\n\nFrom a file.\n\n## Acceptance criteria\n\n- [ ] It works.", strings.Join(r.frontmatter("issues/open/body-issue.md").Body, "\n"))
}

func TestNewKeepsTheHeadingOfTheBodyAndSetsTheTitle(t *testing.T) {
	r := newTestRepo(t)
	r.write("body.md", "# Some heading\n\n## Summary\n\nText.\n")

	r.mustRun("new", "body-issue", "--title", "Real title", "--tags", "bug", "--body", r.pathOf("body.md"))

	equal(t, "# Real title", r.frontmatter("issues/open/body-issue.md").Body[1])
}

func TestNewRefusesABodyWithoutASectionOfTheTemplate(t *testing.T) {
	r := newTestRepo(t)
	r.write("body.md", "Only text.\n")

	res := r.run("new", "body-issue", "--body", r.pathOf("body.md"))

	equal(t, 1, res.exit)
	contains(t, res.error, "--body has none of the sections of issues/TEMPLATE.md")
}

func TestNewRefusesABodyWithASectionFlag(t *testing.T) {
	r := newTestRepo(t)
	r.write("body.md", "## Summary\n\nText.\n")

	res := r.run("new", "body-issue", "--body", r.pathOf("body.md"), "--summary", "Other text.")

	equal(t, 1, res.exit)
	contains(t, res.error, "--body gives the whole body, so it cannot be used with --summary")
}

func TestNewRefusesASectionFlagWhenTheTemplateHasNoSuchSection(t *testing.T) {
	r := newTestRepo(t)
	r.write("issues/TEMPLATE.md", strings.Replace(kitTemplate(t), "## Out of scope", "## Limits", 1))

	res := r.run("new", "limited-issue", "--out-of-scope", "Nothing.")

	equal(t, 1, res.exit)
	contains(t, res.error, "--out-of-scope fills the Out of scope section, but issues/TEMPLATE.md has no Out of scope section.")
}
