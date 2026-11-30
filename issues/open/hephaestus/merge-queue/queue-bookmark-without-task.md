---
title: "Let the merge queue land a change that only files issues"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, merge-queue] # The components that the work touches, for example [widget-scheduler, plan]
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

# Let the merge queue land a change that only files issues

## Summary

A bookmark that only adds or changes issue files must be able to land through the merge queue, also
when no task has it as its bookmark.

## Context

Feedback from an agent in Polystore, 2026-11-30. A newly filed open issue could not land on its own,
and rode along under another bookmark.

The merge queue merges tasks: each task is an issue with a `bookmark` ([[merge-order-planner]]).
`mergeorder.Compute` fails for a task with no bookmark. A bookmark that only files an issue has no
task, because the new issue is open and is not the work.

## Acceptance criteria

- [ ] The merge queue takes bookmarks that no task names, for example with `--bookmark <name>`, and
      in the data of a message.
- [ ] Such a bookmark goes through the same steps: conflicts, versions, checks.
- [ ] The report lists it as a bookmark with no tasks.
- [ ] Tests cover a bookmark that only adds an issue, with and without tasks in the same run.

## Out of scope

## Notes

## Resolution
