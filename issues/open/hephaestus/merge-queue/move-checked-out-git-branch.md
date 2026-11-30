---
title: "Move a merged git branch that a worktree has checked out"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [bug, merge-queue, git] # The components that the work touches, for example [widget-scheduler, plan]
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

# Move a merged git branch that a worktree has checked out

## Summary

In a git repo, `hephaestus merge-queue` does not move a merged branch that a worktree has checked
out. It only warns. The branch then stays behind the line, and a person must move it by hand.

## Context

Feedback from an agent in another project (movie-night), 2026-11-30: the merge queue warned that it
could not move the branch `ai/vote-ticket`, because the worktree of the agent had it checked out.

`gitLine.Land` in `internal/hephaestus/mergequeue/line.go` runs `git branch -f <branch> <copy>`, which
git refuses for a branch that a worktree has checked out, and adds a warning. In jj, the working copy
of a worker follows the rebase ([[0003-rebase-the-bookmarks-of-the-tasks]]). Git has no equivalent.

## Acceptance criteria

- [ ] When the worktree that has the branch is clean and at the commit that the run tried, the merge
      queue moves the branch in that worktree, for example with `git -C <worktree> reset --keep
      <copy>`, so that the files of the worktree follow.
- [ ] When the worktree has changes, or the branch moved, the branch stays, and the warning names the
      worktree and the command that moves it.
- [ ] The `undo` of the report puts such a branch back too.
- [ ] Tests cover a clean worktree, a worktree with changes, and the undo.

## Out of scope

- Worktrees of other git directories.

## Notes

## Resolution
