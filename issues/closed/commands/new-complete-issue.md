---
title: "Make a complete issue with one new command"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, new]   # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-30
closed: 2026-12-03     # YYYY-MM-DD. Set this only when state is closed.
owner: corp-3c/new-fills-every-section # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/new-fills-every-section # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [new-fills-every-section] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {session-id: "c6228505-7982-4852-b893-9f60823a5d5b"} # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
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

- [x] `new --summary <text>` replaces the placeholder of the Summary section.
- [x] `new --criteria <text>` adds one `- [x] <text>` item to the Acceptance criteria for each use,
      in order, in place of the placeholder. With `--state closed` and the resolution `completed`,
      the items are checked: `- [x]`.
- [x] `new --state closed -m <text>` fills the Resolution section, as `close -m` does. `-m` without
      `--state closed` is an error.
- [x] `new` warns on stderr when it makes an issue without `--tags`, and tells the built-in tags.
- [x] The MCP tool of `new` has the same arguments.
- [x] The help of `new` has an example of a retroactive issue: `--state closed`, `--summary`,
      `--criteria`, `-m`, and `--owner`.
- [x] Tests cover each flag, and the error of `-m` without `--state closed`.
- [x] `new --start` starts the issue at once, with the same flags and rules as `sisyphus start` (`--owner`, `--bookmark`, `--workspace`, and the claim).
- [x] `new` has a flag for each section of the template: also `--out-of-scope` and `--notes`.
- [x] The help of `new` names `edit <name> <section> <text>` (with `--append`) for later changes, and the help of `edit` names the flags of `new`.
- [x] `new --body -` reads the whole body from standard input, or `--body <file>` from a file, in place of the body of the template. It fails if the body has none of the sections of the template.

## Out of scope

- An owner for `close`, and a lint warning for a closed issue with no owner: that is
  [[close-records-owner]].

## Notes

- 2026-11-30: a second request, from an agent in Polystore: one command to file and start an issue, `new … --start`.

- 2026-11-30: a third request, from an agent in another project (voxelvr). It hit "unknown flag: --summary", rewrote the Markdown with Python scripts, and learned of `edit <name> resolution` only from a warning of `close`. Each of its issues was made and closed within a minute, after the work, so that the issue landed in the same jj change. It proposed `sisyphus log` or `new --closed --resolution` for this record; `new --state closed -m` of this issue is that form, and it must run the checks of [[lint-template-placeholders]].

- 2026-11-30: Claude, in this repo, filed about 30 issues with a script that replaced the body after the frontmatter, because `new` takes no body. A body from standard input is the simplest form for an agent that has the whole text.

2026-12-03: started by corp-3c/new-fills-every-section. This issue also covers new-fills-every-section, a request from a tracker on another machine: new must warn when it leaves the Summary, the Context, or the Acceptance criteria with template text.

## Resolution

Done in [[unreleased-new-complete-issue]], with the decision [[0035-new-fills-the-sections-of-the-template]]. `new` fills every section from flags, reads a whole body with `--body`, starts the issue with `--start`, and warns about missing tags and template text. The `sisyphus_new` MCP tool has the same arguments.

