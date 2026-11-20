---
title: "Move the check rules to internal/checks"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [issue-files]    # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/share-parser-libraries # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [share-parser-libraries] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent: "[[issue-files/share-parser-libraries]]" # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: ["[[issue-files/markdown-and-issuefile-packages]]"] # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Move the check rules to internal/checks

## Summary

Move the rules of acceptance checks from cmd/sisyphus to internal/checks: criteria, check lines, scripts, and result fields. The runner stays in cmd/sisyphus.

## Context

The parse of criteria, check lines, scripts, and result fields of cmd/sisyphus/checks.go moves to internal/checks. The runner stays in cmd/sisyphus.

## Acceptance criteria

- [x] internal/checks has the tests of the rules. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run "TestParseCriteria|TestParseScripts|TestCodeSpan|TestCheckedLine" ./internal/checks`
- [x] The languages of the rules and the interpreters of the runner are the same. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestEveryLanguageOfACheckScriptHasAnInterpreter ./cmd/sisyphus/`
- [x] cmd/sisyphus has no copy of the rules. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `! grep -q "func parseCriteria\|func ParseCriteria\|criterionPattern" cmd/sisyphus/*.go`
- [x] The Windows build still vets. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `GOOS=windows go vet ./cmd/sisyphus/`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- The port in the dash: [[dash-uses-shared-parser]].

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-shared-parser-packages]]. See [[0005-shared-parser-packages-in-internal]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
