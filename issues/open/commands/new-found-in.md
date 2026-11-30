---
title: "Make a bug found during a task cheap to file"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, new]   # The components that the work touches, for example [widget-scheduler, plan]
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

# Make a bug found during a task cheap to file

## Summary

Add `sisyphus new --found-in <issue>`, which makes a bug issue that links to the issue where the bug
was found, and tell agents in the guide that a bug they find becomes a new issue, not a note.

## Context

Feedback from an agent in another project (polyconnect), 2026-11-30. It found a real bug (junk
handshakes can freeze a group chat) and wrote it in the Notes of a large feature issue, not in an
issue of its own. Nobody will find it there.

`new` has `--deferred-from`, for work that an issue or a bookmark deferred. A found bug is not
deferred work, but the link has the same shape. See also [[new-complete-issue]], which adds the flags
for a complete issue in one command.

## Acceptance criteria

- [ ] `new --found-in <issue>` sets the tag `bug`, records the link to the issue (a field such as
      `found-in:`, or `deferred-from`; decide which), and appends a dated line with a link to the new
      issue to the Notes of the issue where the bug was found.
- [ ] `--found-in` fails if the issue does not exist.
- [ ] [[agent-guide]] tells: a bug that you find during a task becomes a new issue with
      `--found-in`, not a note.
- [ ] The MCP tool of `new` has the same argument.
- [ ] Tests cover the field, the tag, the note in the other issue, and a missing issue.

## Out of scope

## Notes

## Resolution
