---
title: "Warn when an issue closes with criteria that do not hold"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, commands] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-12-03
closed: 2026-12-03     # YYYY-MM-DD. Set this only when state is closed.
owner: corp-3c/close-waits-for-checks # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/close-waits-for-checks # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [close-waits-for-checks] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []         # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Warn when an issue closes with criteria that do not hold

## Summary

When an issue closes as completed, sisyphus close must warn about each acceptance criterion that is not ticked: a check that failed, a check that is not ticked, and a criterion without a check that nobody ticked.

## Context

sisyphus run-checks keeps the result of each check on its criterion: the checkbox, `✅ <date>` for a pass, and `[failed:: <date>]` for a failure. sisyphus close does not read these results. An agent can close an issue whose checks fail, or that it never ran, and nothing tells it. The same is true for a criterion without a check that nobody ticked.

A run of the checks can take minutes, so close must not run them. A warning that reads the checkboxes costs nothing. Close already warns, and does not refuse, for open sub-issues, for issues that still depend on the issue, and for an empty Resolution section. Agents are told to read the warnings of each command.

[[lint-template-placeholders]] is related: it makes close warn when a section still holds the template text.

## Acceptance criteria

- [x] A close warns about a criterion whose check failed, with the date of the failure. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestCloseWarnsAboutFailedCheck ./cmd/sisyphus/`
- [x] A close warns about a criterion with a check that is not ticked. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestCloseWarnsAboutCheckNotTicked ./cmd/sisyphus/`
- [x] A close warns about a criterion without a check that is not ticked. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestCloseWarnsAboutManualCriterion ./cmd/sisyphus/`
- [x] A close gives no criteria warning when each criterion is ticked or cancelled, or when the section holds only the template text. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestCloseWithoutCriteriaWarning ./cmd/sisyphus/`
- [x] An abandon gives no criteria warning. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestAbandonIgnoresCriteria ./cmd/sisyphus/`
- [x] `update <name> closed` gives the same warnings as close. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestUpdateClosedWarnsAboutCriteria ./cmd/sisyphus/`
- [x] The decision to warn and not to refuse is recorded. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `ls design/decisions/cli/ | grep -q warn-on-close-with-unmet-criteria`
- [x] The docs of close and update tell about the warning. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `grep -q "acceptance criterion" docs/sisyphus-close.md && grep -q "acceptance criterion" docs/sisyphus-update.md`
- [x] The tests of the repo pass. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test ./...`

## Out of scope

- Close does not run the checks. Run sisyphus run-checks before the close.
- A refusal of the close. See the decision record.
- Placeholders in other sections. [[lint-template-placeholders]] covers them.

## Notes

2026-12-03: The close warns and continues. The decision is Proposed, because a human must decide if a warning is enough.

## Resolution

A close with the resolution completed warns about each acceptance criterion that is not ticked, and gives the date of a failed check. It reads only the checkboxes. See [[0035-warn-on-close-with-unmet-criteria]] and [[unreleased-close-warns-about-criteria]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
