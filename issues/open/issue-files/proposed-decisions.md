---
title: "Track proposed decisions that wait for a human"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, decisions, lint] # The components that the work touches, for example [widget-scheduler, plan]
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

# Track proposed decisions that wait for a human

## Summary

A proposed decision must have a place that a command can list, for example
`sisyphus decisions pending`, and lint must report a decision number that two records or proposals
claim.

## Context

Feedback from an agent in Polystore, 2026-11-30, one of the three most costly problems there. About
a dozen proposed decisions that wait for approval are in the text of closed issues, in many places,
and two of them claim the same number (D25).

sisyphus has no notion of a decision: the decision records of this repo are a convention of
[[CONTRIBUTING#Decisions]], with a `Status:` line. The merge queue renumbers records that collide in
`design/decisions/` ([[renumber-versions-on-merge]]), but not numbers in the text of issues. See
also [[dated-note-entries]], which can add a command that makes a decision record.

## Acceptance criteria

- [ ] A decision record tells where a proposed decision lives: a decision record file with
      `Status: Proposed`, or a section or field of an issue.
- [ ] A command lists the pending proposals, with their number, title, issue, and date.
- [ ] `lint` reports a decision number that two records or proposals in the same directory claim.
- [ ] The docs tell agents to propose a decision in that place.
- [ ] Tests cover the list and the lint problem.

## Out of scope

- An approval workflow. A human changes the status by hand.

## Notes

## Resolution
