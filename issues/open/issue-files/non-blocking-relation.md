---
title: "Add a relation between issues that does not block"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, graph] # The components that the work touches, for example [widget-scheduler, plan]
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

# Add a relation between issues that does not block

## Summary

Add a relation such as `related` or `builds-on`, which `graph` shows and `list --ready` ignores, so
that an issue can name work that it builds on without waiting for it.

## Context

Feedback from an agent in another project (polyconnect), 2026-11-30. There, `depends-on` mostly
means "builds on", and work went ahead while those issues were still open. Because `depends-on` means
"must close before this one can start" ([[sisyphus-depends-on]]), `list --ready` hides most of the
work that can be done.

## Acceptance criteria

- [ ] An issue field, for example `related: []`, takes a list of quoted wikilinks, as `depends-on`
      does. A decision record tells the name and the meaning.
- [ ] `lint` checks that each target exists. A cycle is not a problem.
- [ ] `list --ready` and `--blocked` ignore the field.
- [ ] `graph` draws the relation, in a style that is not the style of `depends-on`.
- [ ] `show` and `--json` list it, and a command adds and removes a target, as
      [[sisyphus-depends-on]] does.
- [ ] `rename` changes the links in it.
- [ ] The MCP tools have the same command.
- [ ] Tests cover lint, ready, graph, and rename.

## Out of scope

- A change of the meaning of `depends-on`.
- A change of the issues of polyconnect. Its owner moves its "builds on" links.

## Notes

## Resolution
