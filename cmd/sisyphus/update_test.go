package main

import (
	"encoding/json"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

const updateTarget = "update-target-issue"

func createUpdateTarget(r *testRepo, options ...string) {
	r.t.Helper()
	r.mustRun(append([]string{"new", updateTarget}, options...)...)
}

func TestUpdateStartsAnIssue(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	equal(t, "issues/in-progress/"+updateTarget+".md", strings.TrimSpace(res.output))
	isTrue(t, !r.exists("issues/open/"+updateTarget+".md"), "the open file is gone")
	doc := r.frontmatter("issues/in-progress/" + updateTarget + ".md")
	equal(t, "in-progress", doc.Get("state"))
	equal(t, "ai/work", doc.Get("bookmark"))
	equal(t, "", doc.Get("resolution"))
	equal(t, "", doc.Get("closed"))
}

func TestUpdateClosesAnIssueAsCompletedAndKeepsTheBookmark(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--state", "in-progress", "--bookmark", "ai/work")

	res := r.run("update", updateTarget, "closed", "--resolution", "completed")

	equal(t, 0, res.exit)
	equal(t, "issues/closed/"+updateTarget+".md", strings.TrimSpace(res.output))
	isTrue(t, !r.exists("issues/in-progress/"+updateTarget+".md"), "the in-progress file is gone")
	doc := r.frontmatter("issues/closed/" + updateTarget + ".md")
	equal(t, "closed", doc.Get("state"))
	equal(t, "completed", doc.Get("resolution"))
	equal(t, today(), doc.Get("closed"))
	equal(t, "ai/work", doc.Get("bookmark"))
}

func TestUpdateClosesAnOpenIssueAsAbandoned(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "closed", "--resolution", "abandoned")

	equal(t, 0, res.exit)
	equal(t, "abandoned", r.frontmatter("issues/closed/"+updateTarget+".md").Get("resolution"))
}

func TestUpdateStopsWorkAndClearsTheBookmark(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--state", "in-progress", "--bookmark", "ai/work")

	res := r.run("update", updateTarget, "open")

	equal(t, 0, res.exit)
	equal(t, "issues/open/"+updateTarget+".md", strings.TrimSpace(res.output))
	doc := r.frontmatter("issues/open/" + updateTarget + ".md")
	equal(t, "open", doc.Get("state"))
	equal(t, "", doc.Get("bookmark"))
	equal(t, "", doc.Get("resolution"))
	equal(t, "", doc.Get("closed"))
}

func TestUpdateKeepsAnExistingBookmarkWhenNoneIsGiven(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--state", "in-progress", "--bookmark", "ai/work")

	res := r.run("update", updateTarget, "in-progress")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	equal(t, "ai/work", r.frontmatter("issues/in-progress/"+updateTarget+".md").Get("bookmark"))
}

func TestUpdateSetsOwnerApproverWorkspaceAndMetadata(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "in-progress",
		"--bookmark", "ai/work",
		"--owner", "alice",
		"--approver", "bob",
		"--workspace", "sisyphus-work",
		"--metadata", "session-id=session-123")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	doc := r.frontmatter("issues/in-progress/" + updateTarget + ".md")
	equal(t, "alice", doc.Get("owner"))
	equal(t, "bob", doc.Get("approver"))
	equal(t, "[sisyphus-work]", doc.Get("workspaces"))
	equal(t, `{session-id: "session-123"}`, doc.Get("metadata"))
}

func TestUpdateMergesMetadataAndKeepsItWhenClosed(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--state", "in-progress", "--bookmark", "ai/work",
		"--owner", "alice", "--metadata", "session-id=session-123")

	r.mustRun("update", updateTarget, "in-progress", "--metadata", "note=half-done")
	res := r.run("update", updateTarget, "closed", "--resolution", "completed")

	equal(t, 0, res.exit)
	doc := r.frontmatter("issues/closed/" + updateTarget + ".md")
	equal(t, `{note: "half-done", session-id: "session-123"}`, doc.Get("metadata"))
	equal(t, "alice", doc.Get("owner"))
	equal(t, "ai/work", doc.Get("bookmark"))
}

func TestUpdateAppendsToWorkspacesWithoutDuplicating(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--state", "in-progress", "--bookmark", "ai/work", "--workspace", "sisyphus-work")

	r.mustRun("update", updateTarget, "in-progress", "--workspace", "sisyphus-work-2")
	r.mustRun("update", updateTarget, "in-progress", "--workspace", "sisyphus-work")

	doc := r.frontmatter("issues/in-progress/" + updateTarget + ".md")
	equal(t, "[sisyphus-work, sisyphus-work-2]", doc.Get("workspaces"))
}

func TestUpdateClearsOwnerButKeepsWorkspacesApproverAndMetadataWhenReopened(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--state", "in-progress", "--bookmark", "ai/work",
		"--owner", "alice", "--approver", "bob", "--workspace", "sisyphus-work", "--metadata", "session-id=session-123")

	res := r.run("update", updateTarget, "open")

	equal(t, 0, res.exit)
	doc := r.frontmatter("issues/open/" + updateTarget + ".md")
	equal(t, "", doc.Get("owner"))
	equal(t, "", doc.Get("bookmark"))
	equal(t, "bob", doc.Get("approver"))
	equal(t, "[sisyphus-work]", doc.Get("workspaces"))
	equal(t, `{session-id: "session-123"}`, doc.Get("metadata"))
}

func TestUpdateMovesTheIssueWithGitMvInAGitRepo(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)
	r.git("init", "-q")
	r.git("add", "-A")
	r.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "initial")

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	isTrue(t, !r.exists("issues/open/"+updateTarget+".md"), "the open file is gone")
	isTrue(t, r.exists("issues/in-progress/"+updateTarget+".md"), "the issue moved")

	cmd := exec.Command("git", "status", "--porcelain=v1")
	cmd.Dir = r.root
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	output := string(raw)
	isTrue(t, !strings.Contains(output, "??"), "nothing is untracked: "+output)
	isTrue(t, !strings.Contains(output, " D "), "nothing is an unstaged delete: "+output)
	movedAsRename := strings.Contains(output, "issues/open/"+updateTarget+".md -> issues/in-progress/"+updateTarget+".md")
	movedAsStagedDeleteAndAdd := strings.Contains(output, "D  issues/open/"+updateTarget+".md") &&
		strings.Contains(output, "A  issues/in-progress/"+updateTarget+".md")
	isTrue(t, movedAsRename || movedAsStagedDeleteAndAdd, "the move is staged in the git index: "+output)
}

func TestUpdateMovesAnIssueThatGitDoesNotTrackInAGitRepo(t *testing.T) {
	r := newTestRepo(t)
	r.git("init", "-q")
	r.git("add", "-A")
	r.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "initial")
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	isTrue(t, !r.exists("issues/open/"+updateTarget+".md"), "the open file is gone")
	isTrue(t, r.exists("issues/in-progress/"+updateTarget+".md"), "the issue moved")
}

func TestUpdateMovesTheIssueWithPlainRenameWithoutGit(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 0, res.exit)
	isTrue(t, !r.exists("issues/open/"+updateTarget+".md"), "the open file is gone")
	isTrue(t, r.exists("issues/in-progress/"+updateTarget+".md"), "the issue moved")
}

func TestUpdateChangesPriorityEffortAndTags(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "open", "--priority", "critical", "--effort", "large", "--tags", "plan, widget-scheduler ,,repo")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	doc := r.frontmatter("issues/open/" + updateTarget + ".md")
	equal(t, "critical", doc.Get("priority"))
	equal(t, "large", doc.Get("effort"))
	equal(t, "[plan, widget-scheduler, repo]", doc.Get("tags"))
}

func TestUpdateKeepsPriorityEffortAndTagsWhenNotGiven(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r, "--priority", "high", "--effort", "large", "--tags", "plan")

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 0, res.exit)
	doc := r.frontmatter("issues/in-progress/" + updateTarget + ".md")
	equal(t, "high", doc.Get("priority"))
	equal(t, "large", doc.Get("effort"))
	equal(t, "[plan]", doc.Get("tags"))
}

func TestUpdateRejectsAnInvalidPriorityOrEffort(t *testing.T) {
	cases := []struct{ flag, value string }{
		{"--priority", "urgent"},
		{"--effort", "huge"},
	}
	for _, c := range cases {
		t.Run(c.flag, func(t *testing.T) {
			r := newTestRepo(t)
			createUpdateTarget(r)

			res := r.run("update", updateTarget, "open", c.flag, c.value)

			equal(t, 1, res.exit)
			contains(t, res.error, "Invalid "+strings.TrimPrefix(c.flag, "--"))
		})
	}
}

func TestUpdateWarnsWhenAnInProgressIssueHasNoBookmark(t *testing.T) {
	r := newTestRepo(t)
	r.write(".jj/repo/store", "") // the warning is only for a jj repo
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "in-progress")

	equal(t, 0, res.exit)
	contains(t, res.error, "has no bookmark")
	isTrue(t, r.exists("issues/in-progress/"+updateTarget+".md"), "the issue moved")
}

func TestUpdateAcceptsEveryFormOfTheName(t *testing.T) {
	for _, reference := range []string{updateTarget, "[[" + updateTarget + "]]", "#" + updateTarget, "issues/open/" + updateTarget + ".md"} {
		t.Run(reference, func(t *testing.T) {
			r := newTestRepo(t)
			createUpdateTarget(r)

			res := r.run("update", reference, "in-progress", "--bookmark", "ai/work")

			equal(t, 0, res.exit)
			isTrue(t, r.exists("issues/in-progress/"+updateTarget+".md"), "the issue moved")
		})
	}
}

func TestUpdateDefaultsToCompletedWhenClosingWithoutAResolution(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)
	r.mustRun("edit", updateTarget, "resolution", "Completed.")

	res := r.run("update", updateTarget, "closed")

	equal(t, 0, res.exit)
	equal(t, "", res.error)
	equal(t, "completed", r.frontmatter("issues/closed/"+updateTarget+".md").Get("resolution"))
}

func TestUpdateRejectsAResolutionWhenTheNewStateIsNotClosed(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)

	res := r.run("update", updateTarget, "in-progress", "--resolution", "completed")

	equal(t, 1, res.exit)
	contains(t, res.error, "only when the new state is closed")
	isTrue(t, r.exists("issues/open/"+updateTarget+".md"), "the issue did not move")
}

func TestUpdateRefusesToReopenAClosedIssue(t *testing.T) {
	for _, state := range []string{"open", "in-progress"} {
		t.Run(state, func(t *testing.T) {
			r := newTestRepo(t)
			createUpdateTarget(r, "--state", "closed", "--resolution", "completed")

			res := r.run("update", updateTarget, state)

			equal(t, 1, res.exit)
			contains(t, res.error, "a closed issue stays closed")
			contains(t, res.error, "[["+updateTarget+"]]")
			isTrue(t, r.exists("issues/closed/"+updateTarget+".md"), "the issue did not move")
		})
	}
}

func TestUpdateReportsAMissingIssue(t *testing.T) {
	r := newTestRepo(t)

	res := r.run("update", "no-such-issue", "open")

	equal(t, 1, res.exit)
	contains(t, res.error, "No issue named 'no-such-issue'")
}

func TestUpdateReportsAnIssueInMoreThanOneDirectory(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)
	r.write("issues/closed/"+updateTarget+".md", r.read("issues/open/"+updateTarget+".md"))

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 1, res.exit)
	contains(t, res.error, "more than one state directory")
}

func TestUpdateCorrectsAStateFieldThatDoesNotMatchTheDirectory(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)
	path := "issues/open/" + updateTarget + ".md"
	r.write(path, strings.Replace(r.read(path), "state: open\n", "state: closed\n", 1))

	res := r.run("update", updateTarget, "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, 0, res.exit)
	contains(t, res.error, "its state field was 'closed'")
	equal(t, "in-progress", r.frontmatter("issues/in-progress/"+updateTarget+".md").Get("state"))
}

func TestUpdateKeepsInlineCommentsAndTheBody(t *testing.T) {
	r := newTestRepo(t)
	createUpdateTarget(r)
	path := "issues/open/" + updateTarget + ".md"
	r.write(path, strings.Replace(r.read(path), "state: open\n", "state: open            # open | in-progress | closed\n", 1))
	before := r.frontmatter(path)

	r.mustRun("update", updateTarget, "in-progress", "--bookmark", "ai/work")

	after := r.frontmatter("issues/in-progress/" + updateTarget + ".md")
	isTrue(t, slices.ContainsFunc(after.Front, func(l string) bool { return l == "state: in-progress     # open | in-progress | closed" }), "the state line keeps its comment in its column")
	equalSlices(t, before.Body, after.Body)
	equal(t, len(before.Front), len(after.Front))
}

func TestUpdateRejectsATagWithASpace(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--tags", "bug")

	res := r.run("update", "fix-login-bug", "open", "--tags", "bug, needs  review")

	equal(t, 1, res.exit)
	contains(t, res.error, "'needs-review'")
	equal(t, "[bug]", r.frontmatter("issues/open/fix-login-bug.md").Get("tags"))
}

func TestUpdateToOpenFailsForAnOwnerOrABookmark(t *testing.T) {
	for _, flag := range []string{"--owner", "--bookmark"} {
		r := newTestRepo(t)
		r.mustRun("new", "fix-login-bug", "--state", "in-progress", "--owner", "alice", "--bookmark", "ai/login")

		res := r.run("update", "fix-login-bug", "open", flag, "carol")

		equal(t, 1, res.exit)
		contains(t, res.error, "An open issue has no owner and no bookmark")
		isTrue(t, r.exists("issues/in-progress/fix-login-bug.md"), "the issue does not move")
	}
}

func TestUpdateToOpenStillAcceptsAnEmptyOwner(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--state", "in-progress", "--owner", "alice", "--bookmark", "ai/login")

	r.mustRun("update", "fix-login-bug", "open", "--owner", "")

	equal(t, "", r.frontmatter("issues/open/fix-login-bug.md").Get("owner"))
}

func TestUpdateToInProgressWarnsAboutOpenDependencies(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "first-issue-test")
	r.mustRun("new", "done-issue-test", "--state", "closed")
	r.mustRun("new", "second-issue-test", "--depends-on", "first-issue-test")
	r.mustRun("depends-on", "second-issue-test", "done-issue-test")

	res := r.mustRun("update", "second-issue-test", "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	contains(t, res.error, "Issue 'second-issue-test' is in progress, but it depends on issues that are not closed: first-issue-test.")
	isTrue(t, !strings.Contains(res.error, "done-issue-test"), "a closed dependency is not named")
	isTrue(t, r.exists("issues/in-progress/second-issue-test.md"), "the issue still starts")
}

func TestUpdateToInProgressGivesNoDependencyWarningWhenEveryDependencyIsClosed(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "done-issue-test", "--state", "closed")
	r.mustRun("new", "second-issue-test", "--depends-on", "done-issue-test")

	res := r.mustRun("update", "second-issue-test", "in-progress", "--bookmark", "ai/work", "--owner", "alice")

	equal(t, "", res.error)
}

func TestUpdateWithoutAStateChangesOnlyTheFields(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--state", "in-progress", "--bookmark", "ai/login", "--owner", "alice")

	r.mustRun("update", "fix-login-bug", "--priority", "high")

	doc := r.frontmatter("issues/in-progress/fix-login-bug.md")
	equal(t, "in-progress", doc.Get("state"))
	equal(t, "high", doc.Get("priority"))
	equal(t, "alice", doc.Get("owner"))
}

func TestUpdateWithoutAStateOrAFlagFails(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")

	res := r.run("update", "fix-login-bug")

	equal(t, 1, res.exit)
	contains(t, res.error, "Give a new state, or at least one flag to change")
}

func TestUpdateKeepsTheResolutionAndClosedDateOfAClosedIssue(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")
	r.mustRun("update", "fix-login-bug", "closed", "--resolution", "abandoned")
	r.write("issues/closed/fix-login-bug.md", strings.Replace(r.read("issues/closed/fix-login-bug.md"), "closed: "+today(), "closed: 2020-01-02", 1))

	for _, args := range [][]string{{"update", "fix-login-bug", "--priority", "low"}, {"update", "fix-login-bug", "closed", "--priority", "low"}} {
		res := r.mustRun(args...)

		doc := r.frontmatter("issues/closed/fix-login-bug.md")
		equal(t, "abandoned", doc.Get("resolution"))
		equal(t, "2020-01-02", doc.Get("closed"))
		equal(t, "", res.error)
	}
}

func TestUpdateChangesTheTitleInTheFieldAndTheHeading(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--title", "Fix login")

	r.mustRun("update", "fix-login-bug", "--title", `Fix the "login" loop`)

	content := r.read("issues/open/fix-login-bug.md")
	equal(t, `Fix the "login" loop`, r.frontmatter("issues/open/fix-login-bug.md").Get("title"))
	contains(t, content, "\n# Fix the \"login\" loop\n")
	isTrue(t, !strings.Contains(content, "# Fix login\n"), "the old heading is gone")
}

func TestUpdateRejectsATitleWithALineBreak(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--title", "Fix login")

	res := r.run("update", "fix-login-bug", "--title", "a\nb")

	equal(t, 1, res.exit)
	equal(t, "Fix login", r.frontmatter("issues/open/fix-login-bug.md").Get("title"))
}

func TestUpdateAddsAndRemovesSingleTags(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--tags", "auth,ui")

	r.mustRun("update", "fix-login-bug", "--add-tags", "bug,auth", "--remove-tags", "ui,not-there")

	equal(t, "[auth, bug]", r.frontmatter("issues/open/fix-login-bug.md").Get("tags"))
}

func TestUpdateRefusesTagsTogetherWithAddTags(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--tags", "auth")

	res := r.run("update", "fix-login-bug", "--tags", "bug", "--add-tags", "ui")

	equal(t, 1, res.exit)
	equal(t, "[auth]", r.frontmatter("issues/open/fix-login-bug.md").Get("tags"))
}

func TestUpdateRejectsAnAddedTagWithASpace(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")

	equal(t, 1, r.run("update", "fix-login-bug", "--add-tags", "needs review").exit)
}

func TestMetadataKeepsValuesWithCommasColonsAndQuotes(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug", "--metadata", `url=http://x:8080/a`)
	r.mustRun("update", "fix-login-bug", "--metadata", `note=x, y`)
	r.mustRun("update", "fix-login-bug", "--metadata", `quote=say "hi", then go`)
	r.mustRun("update", "fix-login-bug", "--metadata", "session=abc")

	var view issueView
	if err := json.Unmarshal([]byte(r.mustRun("show", "fix-login-bug", "--json").output), &view); err != nil {
		t.Fatal(err)
	}
	equal(t, "x, y", view.Metadata["note"])
	equal(t, `say "hi", then go`, view.Metadata["quote"])
	equal(t, "http://x:8080/a", view.Metadata["url"])
	equal(t, "abc", view.Metadata["session"])
}

func TestUpdateReopenMovesAClosedIssueBack(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")
	r.mustRun("update", "fix-login-bug", "closed", "--resolution", "abandoned")

	r.mustRun("update", "fix-login-bug", "open", "--reopen")

	doc := r.frontmatter("issues/open/fix-login-bug.md")
	equal(t, "open", doc.Get("state"))
	equal(t, "", doc.Get("resolution"))
	equal(t, "", doc.Get("closed"))
	notes, _ := markdown.Section(doc.Body, "Notes")
	contains(t, strings.Join(notes, "\n"), "reopened with sisyphus update --reopen, because the close (resolution: abandoned, closed: "+today()+") was a mistake")
}

func TestUpdateErrorForAClosedIssueMentionsReopen(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")
	r.mustRun("update", "fix-login-bug", "closed")

	res := r.run("update", "fix-login-bug", "in-progress")

	equal(t, 1, res.exit)
	contains(t, res.error, "sisyphus update fix-login-bug in-progress --reopen")
}

func TestUpdateReopenFailsForAnIssueThatIsNotClosed(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")

	res := r.run("update", "fix-login-bug", "in-progress", "--reopen")

	equal(t, 1, res.exit)
	contains(t, res.error, "Issue 'fix-login-bug' is open")
}

func TestNoBookmarkWarningInARepoWithoutJJ(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "fix-login-bug")

	equal(t, "", r.mustRun("update", "fix-login-bug", "in-progress", "--owner", "alice").error)
	equal(t, "", r.mustRun(complete("new", "other-issue-test", "--state", "in-progress", "--owner", "alice")...).error)
}

func TestCommandsWorkWithATemplateWithoutTheJJFields(t *testing.T) {
	r := newTestRepo(t)
	var kept []string
	for _, line := range strings.Split(r.read("issues/TEMPLATE.md"), "\n") {
		if !strings.HasPrefix(line, "bookmark:") && !strings.HasPrefix(line, "workspaces:") {
			kept = append(kept, line)
		}
	}
	r.write("issues/TEMPLATE.md", strings.Join(kept, "\n"))

	r.mustRun("new", "fix-login-bug")
	r.mustRun("start", "fix-login-bug", "--owner", "alice")
	r.mustRun("update", "fix-login-bug", "open")
	content := r.read("issues/open/fix-login-bug.md")

	isTrue(t, !strings.Contains(content, "bookmark:"), "no bookmark field is added")
	isTrue(t, !strings.Contains(content, "workspaces:"), "no workspaces field is added")
	equal(t, 0, r.run("lint").exit)
}
