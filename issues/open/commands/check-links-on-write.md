---
title: "Check the links of a file when sisyphus writes it"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, links] # The components that the work touches, for example [widget-scheduler, plan]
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

# Check the links of a file when sisyphus writes it

## Summary

`new`, `edit`, and `close` must check the wikilinks of the file that they write, and refuse a link to
an issue that does not exist, so that a broken link does not get into a commit.

## Context

Feedback from an agent in another project (voxelvr), 2026-11-30. It committed a broken wikilink in
an issue, and needed a second jj change to fix it. `sisyphus links` and `sisyphus lint` find it, but
nothing runs them when a file is written.

`new` already checks `parent` and `depends-on`. The text of `--context`, `edit`, and `close -m` is not
checked. `edit` with no section already checks the file as lint does, after the editor exits, and
warns.

## Acceptance criteria

- [ ] `new`, `edit <name> <section> <text>`, and `close -m` check the links of the text that they
      write, with the rules of `sisyphus links`.
- [ ] A link with the status `missing` or `ambiguous` makes the command fail, and nothing is
      written. The error names the link, and the suggestion of [[rename-heading]] if there is one.
- [ ] `missing-heading` and `alias-in-table` are warnings.
- [ ] A flag, for example `--allow-broken-links`, writes the text anyway, for a link to an issue that
      is made next.
- [ ] The MCP tools behave in the same way.
- [ ] Tests cover each status, and the flag.

## Out of scope

- A check of files that sisyphus does not write.

## Notes

## Resolution
