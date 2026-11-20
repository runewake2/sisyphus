---
title: "Share the issue parser of sisyphus with the dash"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: large          # small | medium | large | x-large
tags: [dash]           # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed:                # YYYY-MM-DD. Set this only when state is closed.
owner:                 # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark:              # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: []         # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from: "[[dash/move-sisyphus-dash-into-repo]]" # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Share the issue parser of sisyphus with the dash

## Summary

Move the issue parser and the check rules of sisyphus into an internal package that cmd/sisyphus and internal/dash/tracker both use, and remove the port.

## Context

internal/dash/tracker is a port of the sisyphus parser and of the check rules (parseChecks, parseScripts, readResults in cmd/sisyphus/checks.go), because that code is in package main. Each change to the rules needs the same change in the port. Now that both are in one module, an internal package can hold the parser for both.

## Acceptance criteria

- [ ] `internal/dash/tracker` does not parse check lines itself.
  check: `! grep -q "func parseScripts" internal/dash/tracker/checks.go`
- [ ] All tests pass.
  check: `go test ./...`

## Out of scope

- The JSON output of `sisyphus list`.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

<Complete this section when you close the issue.
- Completed: tell what was done. Link to the changelog version and the decision records, for example `[[0.0.5]]`.
- Abandoned: tell why the work stopped. Link to the issue or decision that replaces it, if one exists.>
