---
title: "Show the progress of the acceptance criteria"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, list, show] # The components that the work touches, for example [widget-scheduler, plan]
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

# Show the progress of the acceptance criteria

## Summary

`sisyphus list` and `sisyphus show` must show how many acceptance criteria of an issue are checked,
for example `16/722` for a repo and `3/9` for an issue, so that work that is partly done is visible
without a close.

## Context

Feedback from an agent in another project (polyconnect), 2026-11-30. That project works in phases,
and each phase does part of many issues. After two phases, all 73 issues are still open, none is
started, and 16 of their 722 criteria are checked. The real progress is only in the text of the
Notes.

The command that ticks one criterion is [[tick-acceptance-criteria]].

## Acceptance criteria

- [ ] `sisyphus show` tells the count of checked and all criteria, and `--json` has both numbers.
- [ ] `sisyphus list` can show a progress column, for example with a flag, and `--json` has the
      numbers for each issue.
- [ ] `list` can sort or filter by progress, for example only issues with some criteria checked.
- [ ] An issue with no criteria shows no progress, not `0/0`.
- [ ] The MCP tools return the same numbers.
- [ ] Tests cover an issue with no criteria, some, and all checked.

## Out of scope

- A milestone or phase field. See Notes.

## Notes

- The agent also asked for a milestone or phase, so that a slice of work can be recorded against an
  issue without a close. Decide whether a field such as `milestone:` is in scope of sisyphus, or
  whether sub-issues with `parent` already cover it. Create a separate issue if it is.

## Resolution
