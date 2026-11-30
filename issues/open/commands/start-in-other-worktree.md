---
title: "Make start safe with a separate worktree or workspace"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [bug, start]     # The components that the work touches, for example [widget-scheduler, plan]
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

# Make start safe with a separate worktree or workspace

## Summary

`sisyphus start` moves the issue file in the checkout where it runs. When an agent starts an issue
in the main checkout and then makes a worktree for the work, the move stays behind in the main
checkout, and the new worktree does not have it. `start` must warn about it, or make the worktree.

## Context

Feedback from an agent in another project (movie-night), 2026-11-30. The CONTRIBUTING.md of
movie-night says to run `sisyphus start`, then `git worktree add … main`. The move to `in-progress/`
was an uncommitted change in the main checkout. The agent copied the file to the worktree, and
cleaned the main checkout by hand.

This repo says to start the issue in the first change of the work, from the workspace of the work
([[CONTRIBUTING#Issues]], [[AGENTS]]). `start` already takes `--bookmark` and `--workspace`. It does
not compare them with the checkout where it runs.

## Acceptance criteria

- [ ] `start` warns on stderr when `--workspace` names a jj workspace or git worktree other than the
      one where it runs, and tells to run `start` from there.
- [ ] `start` warns on stderr when `--bookmark` names a git branch other than the branch checked out,
      or a jj bookmark that is not on `@` or `@-`.
- [ ] A decision on `start --worktree <path>`, which makes the branch and the worktree (or jj
      workspace) and moves the issue there. Record it as a decision record. If accepted, implement it.
- [ ] The guide of `start` shows the order: make the worktree, then `start` in it.
- [ ] Tests cover both warnings in jj and in git.
- [ ] Without `--bookmark` and `--workspace`, `start` takes them from the checkout where it runs: the jj workspace and the bookmark on `@` or `@-`, or the git worktree and its branch.

## Out of scope

- The CONTRIBUTING.md of movie-night. Its owner swaps the two steps.

## Notes

- 2026-11-30: an agent in another project (voxelvr) asked that `start` fill the bookmark and workspace from the current jj change: nothing filled them.

## Resolution
