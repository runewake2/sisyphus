---
title: "Make common argument mistakes of the CLI clear"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [bug, ux, edit]  # The components that the work touches, for example [widget-scheduler, plan]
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

# Make common argument mistakes of the CLI clear

## Summary

Three mistakes that an agent makes often give unclear errors: a text that starts with `- `, a short
section name, and the name of a command that does not exist. Each must give an error that tells the
fix, or work.

## Context

Found by Claude while it used sisyphus in this repo, 2026-11-30.

- `sisyphus edit demo-issue "acceptance criteria" "- [ ] one"` fails with
  `unknown shorthand flag: ' ' in - [ ] one`. A list item is the most common text of a section, and
  the fix (`--` before the text) is not in the error.
- `sisyphus edit <name> criteria …` fails: "has no section 'criteria'. Its sections are: …,
  Acceptance criteria, …". The error is good, but a unique prefix or word of a heading could match.
- `sisyphus check` and `sisyphus validate` fail with `unknown command "check" for "sisyphus"`, with
  no suggestion. The command is `lint`.

## Acceptance criteria

- [ ] An argument that starts with `- ` (dash and space) is read as text, not as a flag, in `edit`,
      `new`, and `close -m`. If that is not possible, the error tells to put `--` before the text.
- [ ] A section name matches a heading when it matches one heading only, by a whole word or a
      prefix, case-insensitively: `criteria` and `acceptance` match "Acceptance criteria", `scope`
      matches "Out of scope". A name that matches two headings fails, and lists them.
- [ ] An unknown command suggests the nearest command, and `check`, `validate`, and `verify`
      suggest `lint`.
- [ ] Tests cover each case.

## Out of scope

## Notes

## Resolution
