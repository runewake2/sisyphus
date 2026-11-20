---
title: "Move the issue index and the ready and blocked rules to internal/issues"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: large          # small | medium | large | x-large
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
depends-on: ["[[issue-files/markdown-and-issuefile-packages]]", "[[issue-files/wikilink-package]]"] # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Move the issue index and the ready and blocked rules to internal/issues

## Summary

Move the issue index, the issue names, and the rules of list --ready and --blocked from cmd/sisyphus to internal/issues, so that the dash can compute the same states.

## Context

issueIndex (cmd/sisyphus/index.go), the name rules, and the rules of list --ready and --blocked move to internal/issues, so that the dash computes the same states.

## Acceptance criteria

- [x] internal/issues has tests of the names, the ambiguity error, the ready rules, and the trace. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run "TestMatch|TestOpenDependencies|TestName|TestTrace" ./internal/issues`
- [x] cmd/sisyphus has no copy of the index. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `! grep -q "type issueIndex\|type Index struct\|func parentsWithOpenSubIssues" cmd/sisyphus/*.go`
- [x] The Windows build still vets. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `GOOS=windows go vet ./cmd/sisyphus/`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- The claims filter of --ready, which uses the claim store of cmd/sisyphus.
- Sub-issues, dependents, and the graph.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-shared-parser-packages]]. See [[0005-shared-parser-packages-in-internal]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
