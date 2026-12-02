---
title: "The merge queue takes the tasks that wait in a queue, and tests them in batches"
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

# The merge queue takes the tasks that wait in a queue, and tests them in batches

## Summary

Agents and humans add tasks to a queue that every workspace sees. A run of the merge queue takes every task that waits, and tests the work in batches of 8, so that work with no conflicts shares one run of the checks.

## Context

The merge queue can run the checks once for a batch of bookmarks (--batch, decision 0004), but the tool worker does one run for each request message, and the role used no batch. When each agent asks for the merge of its own task, many small changes each cost a full run of the checks.

## Acceptance criteria

- [x] hephaestus queue <task>... adds tasks with a bookmark to merge-queue.json in the shared hephaestus directory; without tasks it lists the queue; --remove takes tasks out; --json.
- [x] hephaestus merge-queue --queued takes every task that waits, with the tasks of the request, and a second run at the same time takes none of them.
- [x] Each task that the run merges or leaves out leaves the queue; when the run cannot happen, its tasks wait again.
- [x] A message with no tasks runs the queue when the command has --queued.
- [x] The role merge-queue runs with --queued --batch 8, on a request or a schedule.
- [x] The role implementer adds its issue to the queue when it closes it, and again after a fix of work that a run left out. Each entry keeps the bookmark and the dependencies, so that a run whose tracker does not have the issue merges it.
- [x] Decision record 0006, the README of hephaestus, agent-delegation, and the role file tell the queue.
- [x] Tests: the queue (take, finish, add again, remove, changes at the same time), one run of the checks for five tasks, a task that fails, an empty queue, a run that cannot happen, and the tool agent with an empty request.

## Out of scope

- The scheduler daemon that starts a schedule role.
- A run that a process kill stops leaves its tasks running; a human adds them again.

## Notes

2026-12-02: a human decided that the implementer adds its work to the queue. Each entry now keeps the bookmark and the dependencies, because the implementer closes the issue in its own workspace, where a run in another working copy does not see it.

## Resolution

Added hephaestus queue and merge-queue --queued; the role merge-queue runs with --queued --batch 8. See [[unreleased-merge-queue-takes-the-queue]] and [[0006-the-merge-queue-takes-the-tasks-of-a-queue]].

