---
title: "Move sisyphus-dash into the sisyphus repo"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, dash]  # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/sisyphus-dash-in-repo # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [sisyphus-dash-in-repo] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Move sisyphus-dash into the sisyphus repo

## Summary

Move the code of sisyphus-dash into this repo, in the one Go module, so that the dashboard is built and tested with the other commands.

## Context

sisyphus-dash was a separate repo, with the Go module sisyphus-dash. Its newest work was the bookmark samw/ai/dashboard-activity (commit d7ba1067).

## Acceptance criteria

- [x] `cmd/sisyphus-dash` builds in the module. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go build -o /dev/null ./cmd/sisyphus-dash`
- [x] The tests of the dash packages pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 ./internal/dash/...`
- [x] No Go file imports the old module path. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `! grep -rn "\"sisyphus-dash/" --include=*.go cmd internal`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- [[check-dash-front-end-in-ci]]
- [[dash-front-end-for-go-install]]
- [[share-the-issue-parser-with-dash]]
- [[remove-machine-defaults-from-dash]]

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-sisyphus-dash-in-repo]]. The dash is in `cmd/sisyphus-dash` and `internal/dash/`, with the code of the commit d7ba1067 of the sisyphus-dash repo. See [[0004-sisyphus-dash-in-this-repo]].

