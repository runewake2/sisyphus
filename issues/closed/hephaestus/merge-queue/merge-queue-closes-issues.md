---
title: "The merge queue closes the issues that it merges"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, hephaestus] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-12-02
closed: 2026-12-02     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/merge-queue-queued # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [merge-queue-queued] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []         # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# The merge queue closes the issues that it merges

## Summary

An implementer gives the merge queue an issue in progress, and the merge queue closes the issue when its work is ready to merge.

## Context

The implementer closed its issue before it added the issue to the queue ([[0006-the-merge-queue-takes-the-tasks-of-a-queue]]). A closed issue said that the work was done before it merged, and stayed closed when a run left the work out. A human asked that the merge queue closes the issue once the work is ready to merge.

## Acceptance criteria

- [x] hephaestus queue and hephaestus merge-queue take an issue that is open or in progress.
- [x] The merge queue closes the issue on the line, in the version commit of its bookmark, with a note, in jj and in git repos.
- [x] An issue whose work the run leaves out stays in progress.
- [x] A queued task whose issue the tracker of the run does not have keeps its state from the queue, and closes.
- [x] An issue that the line does not have is a warning, and the work merges.
- [x] hephaestus queue broadcasts bookmark-ready for a task that is not closed, so that the reviews start.
- [x] The role implementer writes the Resolution and adds the issue to the queue, without a close.

## Out of scope

- A release of the claim of the implementer when the merge queue closes the issue: the claim stays until the workspace of the implementer ends the work.

## Notes

2026-12-02: the close goes into the version commit of the bookmark, so the checks see it and a left-out bookmark has none.

## Resolution

The merge queue closes each issue that is open or in progress on its line, in [[unreleased-merge-queue-closes-issues]], with [[0007-the-merge-queue-closes-the-issues-that-it-merges]].

