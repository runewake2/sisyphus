---
title: "Clean up after merge-queue runs"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [bug, merge-queue] # The components that the work touches, for example [widget-scheduler, plan]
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

# Clean up after merge-queue runs

## Summary

The merge queue must leave no scratch workspace, temporary folder, or divergent commit after a run,
and must explain a result name that exists. A `gc` command removes what old runs left.

## Context

Feedback from an agent in Polystore, 2026-11-30.

- Runs left divergent stale commits and `/tmp/hephaestus-merge-queue-*` folders, which a person
  abandoned and deleted by hand. `jjLine.Close` removes the workspace at the end of a run, but not
  when the process is killed. [[version-commit-carries-unrelated-tree]] found one source of the
  divergent commits: `jj workspace update-stale` on a stale workspace.
- A bookmark from an earlier run that day, `merge-queue/2026-11-28-drives`, existed, and a run then
  landed on a stale base. The default name `merge-queue/<date>` already takes a free suffix (`-2`,
  `-3`); an explicit `--name` that exists is refused, and the error tells nothing about the old
  bookmark.

## Acceptance criteria

- [ ] At the start of a run, the merge queue removes the scratch workspaces and folders of runs that
      are no longer running, and tells what it removed.
- [ ] The error for an explicit `--name` that exists tells the commit of the old bookmark, its date,
      and whether `--onto` or a later line contains it.
- [ ] `hephaestus gc` removes merge-queue bookmarks that `main` or a later line contains, the
      leftover workspaces and folders, and the divergent copies that the runs made. `--dry-run`
      lists them.
- [ ] Tests cover a killed run, an existing name, and `gc`.

## Out of scope

## Notes

## Resolution
