---
title: "Record notes as dated entries of a kind"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: large          # small | medium | large | x-large
tags: [feature, notes] # The components that the work touches, for example [widget-scheduler, plan]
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

# Record notes as dated entries of a kind

## Summary

Make it possible to record a note as an entry with a date and a kind, for example `decided`, `built`,
or `found`, and to search the entries by kind and date. Decisions must be easy to find again.

## Context

Feedback from an agent in another project (polyconnect), 2026-11-30. Its Notes sections have 300 to
540 words of paragraphs such as "Decided 2026-11-18…", "Built…", and "Found…". The Notes are the
only place for them, and nobody can ask "what was decided this week".

[[agent-guide]] tells agents to append `"<date>: <text>"` to the Notes with `edit --append`, but the
date and the kind are free text. This repo records its own decisions as numbered decision records,
for example [[0023-lock-and-write-issues-atomically]], and sisyphus has no command to make one.

## Acceptance criteria

- [ ] A decision record tells which of the two ways sisyphus takes, or both:
      dated note entries of a set kind, or a command that makes a numbered decision record and links
      it from the issue.
- [ ] With dated entries: a command appends one entry, `<date> <kind>: <text>`, with the date of
      today. `search` or `list` finds the entries by kind and a date range, in all issues.
- [ ] With decision records: a command makes the next record of a component from a template, and
      appends a link to it in the Notes of the issue.
- [ ] Existing notes in the form `<date>: <text>` still read correctly.
- [ ] The MCP tools have the same commands.
- [ ] Tests cover the chosen way.

## Out of scope

- A conversion of old free-text notes.

## Notes

## Resolution
