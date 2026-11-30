---
title: "Tick acceptance criteria, and warn at close about open ones"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, close] # The components that the work touches, for example [widget-scheduler, plan]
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

# Tick acceptance criteria, and warn at close about open ones

## Summary

Add a command that checks one acceptance criterion of an issue by its number or its text, and make
`close` warn when the issue still has unchecked criteria.

## Context

Feedback from an agent in another project (movie-night), 2026-11-30. The agent checked the
`- [ ]` boxes with sed, because `edit` replaces a whole section. It did not know whether `close`
warns about unchecked boxes: it does not.

[[lint-template-placeholders]] adds the warnings of `close` for template text. This issue adds the
warning for unchecked criteria. [[new-complete-issue]] adds `--criteria` to `new`.

## Acceptance criteria

- [ ] A command, for example `sisyphus check <name> <n|text>...`, checks criteria: `<n>` is the
      number of the item, from 1, and a text matches one item. It fails if a text matches no item,
      or more than one. `--uncheck` clears the box.
- [ ] `sisyphus show` numbers the criteria, so that an agent can find `<n>`.
- [ ] `close` warns on stderr when the issue has unchecked criteria, and lists them. `abandon` does
      not warn.
- [ ] The MCP tools have the same command.
- [ ] Tests cover a number, a text, a text with no match, a text with two matches, and the warning.

## Out of scope

- A failure of `close` for unchecked criteria. A warning is sufficient.

## Notes

- `check` is a possible name, but it can be confused with `lint`. Decide the name.

- 2026-11-30: a second request, from an agent in another project (polyconnect): tick one criterion by a match of its text. Its 73 issues have 722 criteria; a count of the checked ones is [[criteria-progress]].

- 2026-11-30: `edit <name> "Acceptance criteria" --append` puts a blank line before the new item, so the list splits in two. The command that adds or ticks criteria must keep one list.

- 2026-11-30: an agent in another project (voxelvr) asked that `close` refuse an issue with unchecked boxes unless forced. Decide it together with the refusal in [[lint-template-placeholders]].

- 2026-11-30: the bug of the blank line is now [[append-keeps-one-list]].

## Resolution
