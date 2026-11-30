---
title: "Remove the workspaces of work that has landed"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, workspaces] # The components that the work touches, for example [widget-scheduler, plan]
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

# Remove the workspaces of work that has landed

## Summary

A command must list the jj workspaces and git worktrees of the issues, and remove the ones whose
issue is closed and whose bookmark is in `main`, so that old workspace folders do not pile up.

## Context

Feedback from an agent in Polystore, 2026-11-30. Dozens of `../ps-*` folders are left there.

The `workspaces` field of an issue records where the work happened. `sisyphus claims --prune`
removes the claims of removed workspaces, but not the workspaces. [[AGENTS]] tells an agent to
remove its workspace by hand when `main..<bookmark>` is empty.

sisyphus does not manage agents ([[0029-sisyphus-does-not-manage-agents]]). Decide first whether
the removal of a workspace is in sisyphus (VCS data of issues) or in hephaestus.

## Acceptance criteria

- [ ] A decision on the place of the command, in the Notes or a decision record.
- [ ] The command lists each workspace of the repo with its issues, their states, and whether the
      bookmark is in `main`.
- [ ] `--prune` removes each workspace whose issues are all closed and whose bookmark is in `main`:
      `jj workspace forget` and the folder, or `git worktree remove`. It never removes a workspace
      with changes that no commit has, and never the current one.
- [ ] `--dry-run` tells what `--prune` would remove.
- [ ] Tests cover jj and git, a workspace with changes, and one whose bookmark is not in `main`.

## Out of scope

## Notes

## Resolution
