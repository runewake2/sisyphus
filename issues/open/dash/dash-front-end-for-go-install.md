---
title: "Serve the dash front end from a binary of go install"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: medium         # small | medium | large | x-large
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

# Serve the dash front end from a binary of go install

## Summary

Make `go install` give a sisyphus-dash binary that serves the dashboard, or make it fail with a clear message when the front end is not built.

## Context

cmd/sisyphus-dash embeds web/dist, which only make builds. web/dist is ignored except .gitkeep, so go install github.com/runewake2/sisyphus/cmd/sisyphus-dash@latest makes a binary that serves no page. Options: commit the build, or build it in the release.

## Acceptance criteria

- [ ] A binary that has no built front end tells the user how to build it, in the log and on the page.
- [ ] The README of `cmd/sisyphus-dash` tells how to install the command.

## Out of scope

- A release process for binaries.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

<Complete this section when you close the issue.
- Completed: tell what was done. Link to the changelog version and the decision records, for example `[[0.0.5]]`.
- Abandoned: tell why the work stopped. Link to the issue or decision that replaces it, if one exists.>
