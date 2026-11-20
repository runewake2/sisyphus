---
title: "Serve the dashboard of the current repo with sisyphus dashboard"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, dash, cli] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/dashboard-command # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [dashboard-command] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Serve the dashboard of the current repo with sisyphus dashboard

## Summary

Add `sisyphus dashboard [--port <port>]`, which runs sisyphus-dash for the issues of the repo of the current directory.

## Context

sisyphus-dash read only the tracker that -issues names, with the default ~/notes/issues. The human asked for sisyphus dashboard --port 8080, which serves the dashboard of the repo of the current directory.

## Acceptance criteria

- [x] `sisyphus dashboard --port 8080` runs sisyphus-dash with the issues of the repo and the address 127.0.0.1:8080. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestDashboardServesTheIssuesOfTheRepoOnThePort ./cmd/sisyphus/`
- [x] Without sisyphus-dash, the command tells how to install it. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestDashboardWithoutSisyphusDashTellsHowToInstallIt ./cmd/sisyphus/`
- [x] The vault name is the name of the first jj workspace or git worktree. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run "TestDashboardNamesTheVault" ./cmd/sisyphus/`
- [x] Each tracker has its own groups file. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestEachTrackerHasItsOwnGroupsFile ./internal/dash/server/`
- [x] The command has a docs page. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `test -f docs/sisyphus-dashboard.md`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- The defaults of `sisyphus-dash` itself: [[remove-machine-defaults-from-dash]].

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-dashboard-command]]. `sisyphus dashboard` runs sisyphus-dash for the repo; each tracker has its own groups file. See [[0034-dashboard-runs-sisyphus-dash]].

