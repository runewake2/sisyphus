---
title: "List the tags in use"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, tags]  # The components that the work touches, for example [widget-scheduler, plan]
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

# List the tags in use

## Summary

Add a command that lists the tags of the issues, with the count of each, so that a person or an agent
uses the tags that exist and does not make a new spelling.

## Context

Found by Claude while it used sisyphus in this repo, 2026-11-30. To tag about 30 new issues, it had
no way to see which tags the repo uses, and made tags such as `template`, `docs`, `lint`, and
`merge-queue` without a check. `list --tags` filters by tag, and `new --help` names only the built-in
tags `bug` and `feature`.

## Acceptance criteria

- [ ] A command, for example `sisyphus tags`, lists each tag with the count of open, in-progress, and
      closed issues that have it, sorted by count. `--json` has the same data.
- [ ] `new` and `update` warn when a tag is new to the repo and near an existing tag, for example
      `merge-queue` and `mergequeue`.
- [ ] The MCP tools have the same command.
- [ ] Tests cover the list and the warning.

## Out of scope

- A fixed set of tags.

## Notes

## Resolution
