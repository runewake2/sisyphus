package main

import "testing"

func TestCloseWarnsAboutFailedCheck(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [x] It passes. ✅ 2026-11-18\n  check: `true`\n"+
		"- [ ] It fails. [failed:: 2026-11-19] [last-run:: 2026-11-19]\n  check: `false`\n")

	res := r.run("close", "fix-login-bug", "-m", "Done.")

	equal(t, 0, res.exit)
	contains(t, res.error, "Warning: Issue 'fix-login-bug' is closing, but the checks of these acceptance criteria do not pass: 2 (failed since 2026-11-19). Run them with: sisyphus run-checks fix-login-bug\n")
	isTrue(t, r.exists("issues/closed/fix-login-bug.md"), "the issue is closed")
}

func TestCloseWarnsAboutCheckNotTicked(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It passes.\n  check: `true`\n"+
		"- [/] It is in progress.\n  check: [[#slow-check]]\n")

	res := r.run("close", "fix-login-bug", "-m", "Done.")

	equal(t, 0, res.exit)
	contains(t, res.error, "do not pass: 1 (not ticked), 2 (not ticked).")
}

func TestCloseWarnsAboutManualCriterion(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [x] A human checked it.\n- [ ] A human checks it.\n- [ ] A human reads it.\n")

	res := r.run("close", "fix-login-bug", "-m", "Done.")

	equal(t, 0, res.exit)
	contains(t, res.error, "Warning: Issue 'fix-login-bug' is closing, but these acceptance criteria without a check are not ticked: 2, 3. Tick each criterion that holds, or cancel it with [-].\n")
	notContains(t, res.error, "do not pass")
}

func TestCloseWithoutCriteriaWarning(t *testing.T) {
	t.Run("ticked or cancelled", func(t *testing.T) {
		r := newTestRepo(t)
		newIssueWithCriteria(r, "- [x] It passes. ✅ 2026-11-19\n  check: `true`\n"+
			"- [-] It is no longer needed.\n  check: `false`\n- [X] A human checked it.\n")

		res := r.run("close", "fix-login-bug", "-m", "Done.")

		equal(t, 0, res.exit)
		notContains(t, res.error, "acceptance criteria")
	})
	t.Run("template text", func(t *testing.T) {
		r := newTestRepo(t)
		r.mustRun("new", "fix-login-bug")

		res := r.run("close", "fix-login-bug", "-m", "Done.")

		equal(t, 0, res.exit)
		notContains(t, res.error, "acceptance criteria")
	})
}

func TestAbandonIgnoresCriteria(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It fails. [failed:: 2026-11-19]\n  check: `false`\n- [ ] A human checks it.\n")

	res := r.run("abandon", "fix-login-bug", "-m", "Login moved to SSO.")

	equal(t, 0, res.exit)
	notContains(t, res.error, "acceptance criteria")
}

func TestUpdateClosedWarnsAboutCriteria(t *testing.T) {
	r := newTestRepo(t)
	newIssueWithCriteria(r, "- [ ] It passes.\n  check: `true`\n- [ ] A human checks it.\n")

	res := r.run("update", "fix-login-bug", "closed")

	equal(t, 0, res.exit)
	contains(t, res.error, "do not pass: 1 (not ticked).")
	contains(t, res.error, "without a check are not ticked: 2.")

	closed := r.run("update", "fix-login-bug", "closed", "--resolution", "completed")
	notContains(t, closed.error, "acceptance criteria")
}
