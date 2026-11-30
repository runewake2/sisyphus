---
title: "Make a complete issue with one new command"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, new]   # The components that the work touches, for example [widget-scheduler, plan]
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

# Make a complete issue with one new command

## Summary

`sisyphus new` must take the whole body of an issue from flags: `--summary`, `--criteria`
(repeatable, one checkbox each), and, with `--state closed`, the Resolution text. An agent that works
without a terminal then makes a complete issue in one command, also for work that is already done.

## Context

Feedback from an agent in another project (disc-ripper), 2026-11-30.

- `new` has `--context`, but no `--summary` and no `--criteria`. An agent must run `new`, then one
  `edit <name> <section>` for each section. In practice it skips them, and the issue keeps the
  template text (see [[lint-template-placeholders]]).
- The agent often records work after it is done: a bug found and fixed in the same turn.
  `new --state closed` exists, but the agent did not find it, and it does not take the Resolution
  text. `close -m` takes it, so the agent ran `new`, then `close -m`.
- `new` makes issues with `tags: []`, and nothing asks for tags. All the issues of that session
  were clearly a `bug` or a `feature`, but had no tags.

`--context` replaces the placeholder of the Context section (`cmd/sisyphus/cli.go`).

## Acceptance criteria

- [ ] `new --summary <text>` replaces the placeholder of the Summary section.
- [ ] `new --criteria <text>` adds one `- [ ] <text>` item to the Acceptance criteria for each use,
      in order, in place of the placeholder. With `--state closed` and the resolution `completed`,
      the items are checked: `- [x]`.
- [ ] `new --state closed -m <text>` fills the Resolution section, as `close -m` does. `-m` without
      `--state closed` is an error.
- [ ] `new` warns on stderr when it makes an issue without `--tags`, and tells the built-in tags.
- [ ] The MCP tool of `new` has the same arguments.
- [ ] The help of `new` has an example of a retroactive issue: `--state closed`, `--summary`,
      `--criteria`, `-m`, and `--owner`.
- [ ] Tests cover each flag, and the error of `-m` without `--state closed`.
- [ ] `new --start` starts the issue at once, with the same flags and rules as `sisyphus start` (`--owner`, `--bookmark`, `--workspace`, and the claim).

## Out of scope

- An owner for `close`, and a lint warning for a closed issue with no owner: that is
  [[close-records-owner]].

## Notes

- 2026-11-30: a second request, from an agent in Polystore: one command to file and start an issue, `new … --start`.

## Resolution
