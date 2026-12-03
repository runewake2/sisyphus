package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/issues"
)

func TestNewCreatesAnOpenIssueFromTheTemplate(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "retry-backoff")

	equal(t, 0, res.exit)
	equal(t, "issues/open/retry-backoff.md", strings.TrimSpace(res.output))
	doc := r.frontmatter("issues/open/retry-backoff.md")
	equal(t, "Retry backoff", doc.Get("title"))
	equal(t, "open", doc.Get("state"))
	equal(t, "", doc.Get("resolution"))
	equal(t, "medium", doc.Get("priority"))
	equal(t, "medium", doc.Get("effort"))
	equal(t, "[]", doc.Get("tags"))
	equal(t, today(), doc.Get("created"))
	equal(t, "", doc.Get("closed"))
	equal(t, "", doc.Get("bookmark"))
	equal(t, "", doc.Get("deferred-from"))
	equal(t, "", doc.Get("owner"))
	equal(t, "", doc.Get("approver"))
	equal(t, "[]", doc.Get("workspaces"))
	equal(t, "{}", doc.Get("metadata"))
	isTrue(t, slices.ContainsFunc(doc.Body, func(l string) bool { return l == "# Retry backoff" }), "the body has the title")
}

func TestNewLeavesTheFieldCommentsOutOfTheIssue(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "retry-backoff", "--title", "Retry #42 with backoff", "--owner", "alice", "--state", "in-progress", "--bookmark", "ai/work")

	doc := r.frontmatter("issues/in-progress/retry-backoff.md")

	for _, line := range doc.Front {
		f, ok := issuefile.ParseField(line)
		isTrue(t, ok, "a field line: "+line)
		equal(t, "", f.Comment)
		equal(t, strings.TrimRight(line, " \t"), line)
	}
	equal(t, "Retry #42 with backoff", doc.Get("title"))
	equal(t, "alice", doc.Get("owner"))
	equal(t, "in-progress", doc.Get("state"))
}

func TestNewSetsTheGivenOptions(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "retry-backoff",
		"--title", "Add retry backoff",
		"--state", "in-progress",
		"--priority", "high",
		"--effort", "large",
		"--tags", "plan, widget-scheduler ,,repo",
		"--bookmark", "ai/work",
		"--owner", "alice",
		"--approver", "alice",
		"--workspace", "retry-backoff-work",
		"--metadata", "session-id=session-123")

	equal(t, 0, res.exit)
	doc := r.frontmatter("issues/in-progress/retry-backoff.md")
	equal(t, "Add retry backoff", doc.Get("title"))
	equal(t, "high", doc.Get("priority"))
	equal(t, "large", doc.Get("effort"))
	equal(t, "[plan, widget-scheduler, repo]", doc.Get("tags"))
	equal(t, "alice", doc.Get("owner"))
	equal(t, "alice", doc.Get("approver"))
	equal(t, "[retry-backoff-work]", doc.Get("workspaces"))
	equal(t, `{session-id: "session-123"}`, doc.Get("metadata"))
	isTrue(t, slices.ContainsFunc(doc.Body, func(l string) bool { return l == "# Add retry backoff" }), "the body has the title")
}

func TestNewSetsMultipleMetadataEntries(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "open-issue-test", "--metadata", "session-id=session-123,note=hello")

	equal(t, 0, res.exit)
	doc := r.frontmatter("issues/open/open-issue-test.md")
	equal(t, `{note: "hello", session-id: "session-123"}`, doc.Get("metadata"))
}

func TestNewQuotesTitlesWithSpecialCharacters(t *testing.T) {
	r := newTestRepo(t)
	const title = `Spike: try "quotes" # here`

	r.mustRun("new", "quoted-title-test", "--title", title)

	doc := r.frontmatter("issues/open/quoted-title-test.md")
	equal(t, title, doc.Get("title"))
	isTrue(t, slices.ContainsFunc(doc.Front, func(l string) bool { return l == `title: "Spike: try \"quotes\" # here"` }), "the title is quoted")
}

func TestNewWritesDeferredFromAsAQuotedValue(t *testing.T) {
	cases := []struct{ input, expected string }{
		{"other-thing", "[[other-thing]]"},
		{"#other-thing", "[[other-thing]]"},
		{"[[other-thing]]", "[[other-thing]]"},
		{"ai/other-work", "ai/other-work"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			r := newTestRepo(t)

			r.mustRun("new", "deferred-work-test", "--deferred-from", c.input)

			doc := r.frontmatter("issues/open/deferred-work-test.md")
			equal(t, c.expected, doc.Get("deferred-from"))
			isTrue(t, slices.ContainsFunc(doc.Front, func(l string) bool { return strings.HasPrefix(l, `deferred-from: "`+c.expected+`"`) }), "the value is quoted")
		})
	}
}

func TestNewRejectsInvalidNames(t *testing.T) {
	for _, name := range []string{"Step-Deps-Test", "bad_name", "single", "one-two-three-four-five-six-seven", "trailing-", "-leading", "has space"} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t)

			res := r.run("new", "--", name)

			equal(t, 1, res.exit)
			contains(t, res.error, "Invalid issue name")
			isTrue(t, !r.exists("issues/open/"+name+".md"), "no issue is created")
		})
	}
}

func TestNewRejectsAFullNameThatAnIssueAlreadyHas(t *testing.T) {
	for _, existing := range []string{"issues/closed/existing-issue.md", "issues/in-progress/web/existing-issue.md"} {
		t.Run(existing, func(t *testing.T) {
			r := newTestRepo(t)
			r.write(existing, "---\nstate: closed\n---\n")
			name := strings.TrimSuffix(strings.SplitN(existing, "/", 3)[2], ".md")

			res := r.run("new", name)

			equal(t, 1, res.exit)
			contains(t, res.error, "already exists")
			contains(t, res.error, existing)
			isTrue(t, !r.exists("issues/open/"+name+".md"), "no issue is created")
		})
	}
}

func TestNewWarnsWhenOtherFilesHaveTheSameFileName(t *testing.T) {
	cases := []struct{ name, existing, advice string }{
		{"widget-scheduler", "design/widget-scheduler.md", "Put the issue in a subdirectory"},
		{"mixed-case-doc", "design/Mixed-Case-Doc.md", "Put the issue in a subdirectory"},
		{"web/existing-issue", "issues/closed/existing-issue.md", "[[web/existing-issue]]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newTestRepo(t)
			if !r.exists(c.existing) {
				r.write(c.existing, "---\nstate: closed\n---\n")
			}

			res := r.run("new", c.name)

			equal(t, 0, res.exit)
			contains(t, res.error, "Warning: Other files also have the name")
			contains(t, res.error, c.existing)
			contains(t, res.error, c.advice)
			isTrue(t, r.exists("issues/open/"+c.name+".md"), "the issue is created")
		})
	}
}

func TestNewDefaultsAClosedIssueToCompleted(t *testing.T) {
	r := newTestRepo(t)

	res := r.run(complete("new", "closed-issue-test", "--state", "closed")...)

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	equal(t, "completed", r.frontmatter("issues/closed/closed-issue-test.md").Get("resolution"))
}

func TestNewCreatesAClosedIssueWithAResolution(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "closed-issue-test", "--state", "closed", "--resolution", "abandoned")

	equal(t, 0, res.exit)
	equal(t, "issues/closed/closed-issue-test.md", strings.TrimSpace(res.output))
	doc := r.frontmatter("issues/closed/closed-issue-test.md")
	equal(t, "closed", doc.Get("state"))
	equal(t, "abandoned", doc.Get("resolution"))
	equal(t, today(), doc.Get("closed"))
}

func TestNewRejectsAResolutionForAnIssueThatIsNotClosed(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "open-issue-test", "--resolution", "completed")

	equal(t, 1, res.exit)
	contains(t, res.error, "only when the state is closed")
	isTrue(t, !r.exists("issues/open/open-issue-test.md"), "no issue is created")
}

func TestNewWarnsWhenAnInProgressIssueHasNoBookmark(t *testing.T) {
	r := newTestRepo(t)
	r.write(".jj/repo/store", "") // the warning is only for a jj repo

	res := r.run("new", "started-issue-test", "--state", "in-progress")

	equal(t, 0, res.exit)
	contains(t, res.error, "has no bookmark")
	isTrue(t, r.exists("issues/in-progress/started-issue-test.md"), "the issue is created")
}

func TestNewDoesNotWarnWhenAnInProgressIssueHasABookmark(t *testing.T) {
	r := newTestRepo(t)

	res := r.run(complete("new", "started-issue-test", "--state", "in-progress", "--bookmark", "ai/work", "--owner", "alice")...)

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	equal(t, "ai/work", r.frontmatter("issues/in-progress/started-issue-test.md").Get("bookmark"))
}

func TestNewSetsContextReplacingThePlaceholder(t *testing.T) {
	r := newTestRepo(t)

	res := r.run(complete("new", "context-test", "--context", "Steps to reproduce: click the button twice.")...)

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	doc := r.frontmatter("issues/open/context-test.md")
	body := strings.Join(doc.Body, "\n")
	contains(t, body, "## Context\n\nSteps to reproduce: click the button twice.\n\n## Acceptance criteria")
	isTrue(t, !strings.Contains(body, "<Give the background"), "the placeholder is gone")
}

func TestNewContextNeedsAContextSectionInTheTemplate(t *testing.T) {
	r := newTestRepo(t)
	r.write("issues/TEMPLATE.md", strings.Replace(r.read("issues/TEMPLATE.md"), "## Context", "## Background", 1))

	res := r.run(complete("new", "context-test", "--context", "Steps to reproduce: click the button twice.")...)

	equal(t, 1, res.exit)
	contains(t, res.error, "issues/TEMPLATE.md has no Context section. Its sections are: Summary, Background,")
	isTrue(t, !r.exists("issues/open/context-test.md"), "no issue is created")
}

func TestNewRejectsValuesThatAreNotAllowed(t *testing.T) {
	cases := []struct{ option, value string }{
		{"--state", "blocked"},
		{"--priority", "urgent"},
		{"--effort", "huge"},
		{"--resolution", "done"},
	}
	for _, c := range cases {
		t.Run(c.option, func(t *testing.T) {
			r := newTestRepo(t)

			res := r.run("new", "bad-value-test", c.option, c.value)

			isTrue(t, res.exit != 0, "the command fails")
			contains(t, res.error, c.value)
			isTrue(t, !r.exists("issues/open/bad-value-test.md"), "no issue is created")
		})
	}
}

func TestNewRejectsATitleWithAControlCharacter(t *testing.T) {
	for _, title := range []string{"line1\nline2", "carriage\rreturn", "a\ttab", "   "} {
		r := newTestRepo(t)

		res := r.run("new", "fix-login-bug", "--title", title)

		equal(t, 1, res.exit)
		isTrue(t, !r.exists("issues/open/fix-login-bug.md"), "no issue is created for title "+title)
	}
}

func TestNewAcceptsATitleWithUnicodeText(t *testing.T) {
	r := newTestRepo(t)

	r.mustRun("new", "fix-login-bug", "--title", "Fix café ✓ 日本")

	equal(t, "Fix café ✓ 日本", r.frontmatter("issues/open/fix-login-bug.md").Get("title"))
}

func TestNewRejectsATagWithASpace(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "fix-login-bug", "--tags", "needs review, bug")

	equal(t, 1, res.exit)
	contains(t, res.error, "'needs-review'")
	isTrue(t, !r.exists("issues/open/fix-login-bug.md"), "no issue is created")
}

func TestNewOpenIssueFailsForAnOwnerOrABookmark(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "fix-login-bug", "--owner", "alice")

	equal(t, 1, res.exit)
	contains(t, res.error, "An open issue has no owner and no bookmark")
	isTrue(t, !r.exists("issues/open/fix-login-bug.md"), "no issue is created")
}

func TestNewInProgressWarnsAboutAnOpenDependency(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")

	res := r.mustRun("new", "second-issue-test", "--state", "in-progress", "--bookmark", "ai/work", "--depends-on", "first-issue-test")

	contains(t, res.error, "depends on issues that are not closed: first-issue-test.")
}

func TestNewTakesMoreThanOneDependency(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.mustRun("new", "second-issue-test")
	r.mustRun("new", "third-issue-test")

	r.mustRun("new", "comma-issue-test", "--depends-on", "first-issue-test,second-issue-test")
	r.mustRun("new", "repeated-issue-test", "--depends-on", "first-issue-test", "--depends-on", "third-issue-test,first-issue-test")

	equalSlices(t, []string{"first-issue-test", "second-issue-test"}, issues.ParseDependsOn(r.frontmatter("issues/open/comma-issue-test.md").Get("depends-on")))
	equalSlices(t, []string{"first-issue-test", "third-issue-test"}, issues.ParseDependsOn(r.frontmatter("issues/open/repeated-issue-test.md").Get("depends-on")))
}

func TestNewNamesTheDependencyThatDoesNotExist(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")

	res := r.run("new", "second-issue-test", "--depends-on", "first-issue-test,missing-issue-test")

	equal(t, 1, res.exit)
	contains(t, res.error, "'missing-issue-test' does not exist")
	isTrue(t, !r.exists("issues/open/second-issue-test.md"), "no issue is created")
}

func TestNewWarnsWhenDeferredFromNamesNoIssue(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "real-issue-test")

	byName := r.mustRun("new", "deferred-name-test", "--deferred-from", "no-such-issue")
	byLink := r.mustRun("new", "deferred-link-test", "--deferred-from", "[[no-such-issue]]")

	contains(t, byName.error, "--deferred-from names no issue: 'no-such-issue'")
	contains(t, byLink.error, "--deferred-from names no issue: 'no-such-issue'")
	equal(t, "", r.mustRun(complete("new", "from-issue-test", "--deferred-from", "real-issue-test")...).error)
	equal(t, "", r.mustRun(complete("new", "from-bookmark-test", "--deferred-from", "ai/some-work")...).error)
}

func TestNewMakesTheNameFromTheTitle(t *testing.T) {
	r := newTestRepo(t)

	res := r.mustRun("new", "--title", "Fix the login bug")
	again := r.mustRun("new", "--title", "Fix the login bug")

	equal(t, "issues/open/fix-login-bug.md\n", res.output)
	equal(t, "Fix the login bug", r.frontmatter("issues/open/fix-login-bug.md").Get("title"))
	equal(t, "issues/open/fix-login-bug-2.md\n", again.output)
}

func TestNewSuggestsTheNameForATitle(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new", "Fix the login bug")

	equal(t, 1, res.exit)
	contains(t, res.error, `To use it as the title, run: sisyphus new fix-login-bug --title "Fix the login bug"`)
}

func TestNewWithoutANameOrATitleFails(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("new")

	equal(t, 1, res.exit)
	contains(t, res.error, "Give a name, or a --title")
}

func TestWriteCommandsPrintTheChangedIssueAsJSON(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "auth-epic-test")
	r.mustRun("new", "first-issue-test")

	for _, args := range [][]string{
		{"new", "fix-login-bug", "--priority", "high", "--json"},
		{"update", "fix-login-bug", "in-progress", "--json"},
		{"edit", "fix-login-bug", "Summary", "Fix it.", "--json"},
		{"parent", "fix-login-bug", "auth-epic-test", "--json"},
		{"depends-on", "fix-login-bug", "first-issue-test", "--json"},
		{"remote", "fix-login-bug", "https://example.com/issues/1", "--json"},
	} {
		res := r.mustRun(args...)
		var got writeResult
		if err := json.Unmarshal([]byte(res.output), &got); err != nil {
			t.Fatalf("%v: not JSON: %v\n%s", args, err, res.output)
		}
		equal(t, "fix-login-bug", got.Name)
		contains(t, got.Path, "fix-login-bug.md")
		equal(t, "", res.error)
	}
	var last writeResult
	_ = json.Unmarshal([]byte(r.mustRun("update", "fix-login-bug", "--priority", "low", "--json").output), &last)
	equal(t, "in-progress", last.State)
	equal(t, "low", last.Priority)
	equal(t, "[[auth-epic-test]]", last.Parent)
	equalSlices(t, []string{"first-issue-test"}, last.DependsOn)
	equalSlices(t, []string{
		"Issue 'fix-login-bug' is in progress, but it depends on issues that are not closed: first-issue-test.",
	}, last.Warnings)
}
