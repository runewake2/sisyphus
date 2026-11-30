---
title: "Record who did the work of a closed issue"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, close, lint] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-30
closed:                # YYYY-MM-DD. Set this only when state is closed.
owner:                 # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark:              # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: []         # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Record who did the work of a closed issue

## Summary

`sisyphus close` must take `--owner`, and `sisyphus lint` must warn about a completed issue with no
owner, so that each closed issue tells who did the work.

## Context

Feedback from an agent in another project (disc-ripper), 2026-11-30. The agent closed open issues
directly, without `sisyphus start`, so owner, bookmark, and approver stayed empty. That is correct
for a retroactive record of work that is already done, but the record then does not tell who did
the work. `close` has only `-m` and `--json`. `new` has `--owner`.

In this repo, 26 closed issues have no owner (2026-11-30). So the lint check must start as a warning.

## Acceptance criteria

- [ ] `close --owner <name>` sets the owner, also when the issue is open. Without the flag, the owner
      of the issue stays.
- [ ] `close --bookmark <name>` sets the bookmark, for the same reason.
- [ ] `close` warns on stderr when the closed issue has no owner, and tells about `--owner`.
- [ ] `sisyphus lint` warns about each issue that is closed as `completed` and has no owner.
- [ ] The MCP tool of `close` has the same arguments.
- [ ] Tests cover the flags and both warnings.

## Out of scope

- An owner for an abandoned issue. Nobody did the work.

## Notes

## Resolution
