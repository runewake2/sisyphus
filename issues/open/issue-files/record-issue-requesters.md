---
title: "Record who asked for an issue"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, priority] # The components that the work touches, for example [widget-scheduler, plan]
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

# Record who asked for an issue

## Summary

An issue must be able to record each person, agent, or project that asked for it, so that `list` can
sort by demand. Today a second request is only a line in the Notes.

## Context

Found by Claude while it used sisyphus in this repo, 2026-11-30. Feedback from five agents in other
projects came in on one day. Many requests were the same, and Claude added "a second request, from
…" to the Notes of about ten issues. The count of requests is a good signal for priority, but no
command can read it.

`metadata` holds arbitrary key-value notes, but one value per key.

## Acceptance criteria

- [ ] A field, for example `requested-by: []`, holds a list of names, with the date of each request.
- [ ] A command adds a name to it, for example `sisyphus request <name> <who>`, and appends no note.
- [ ] `list` can show and sort by the count, and `--json` has the list.
- [ ] `new` takes the first name, for example `--requested-by`.
- [ ] The MCP tools have the same command and argument.
- [ ] Tests cover the field, the command, and the sort.

## Out of scope

## Notes

## Resolution
