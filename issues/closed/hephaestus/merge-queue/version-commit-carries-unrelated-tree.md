---
title: "Keep a version commit to the version files only"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [bug, merge-queue, jj] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-30
closed: 2026-11-30     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/version-commit-guard # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [version-commit-guard] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Keep a version commit to the version files only

## Summary

The commit "merge-queue: give versions to <bookmark>" of a jj run can delete or revert code of the bookmark that it lands. The merge queue must not snapshot a working copy that it did not write, and it must refuse a version commit that changes a file it did not write.

## Context

An agent in Polystore reported this. Two times, the version commit of a merge-queue run changed more files than the version files. The bookmarks after it were built on the broken tree. A human repaired both by hand.

- `aaa50a0bbf5e` (0.0.132, `samw/ai/lan-fast-path`) reverted 16 files.
- `8a495cb16694` (0.0.136, `samw/ai/export-on-every-data-drive`) reverted 11 files, 644 lines.

The Polystore issue is `issues/open/project/merge-queue-reverted-lan-fast-path.md` in that repo.

The mechanism, from the jj operation log of the second case:

1. `jjLine.Pick` runs `jj duplicate -r <commit> --insert-before @` in the scratch workspace (operation `445885e73d13`).
2. jj snapshots the working copy before the command.
3. The files on disk were behind the checkout that jj recorded: 11 files were not on disk. The snapshot recorded them as deleted, so the empty working-copy commit `031b52d5` became `b78e72e3`.
4. `jjLine.CommitFiles` runs `jj commit -m 'merge-queue: give versions …'` (operation `8a8b4c654f`). It committed the deletions together with the version files.

Possible causes of the stale disk:

- Intermittent virtiofs errors on the shared jj store (lock, `EEXIST`, `EACCES`) during the checkout after each duplicate.
- An external jj process (a branching snapshot or visualize process) that ran at the same time. The operation log has "reconcile divergent operations".

The code:

- `jjLine.Pick` and `jjLine.CommitFiles` in `internal/hephaestus/mergequeue/line.go`. No jj command of the line, other than the two in `Close` and `newJJLine`, uses `--ignore-working-copy`.
- The version step in `internal/hephaestus/mergequeue/mergequeue.go`: `decisions.Apply`, then `release.Apply`, then `CommitFiles`.
- `jjLine.Land` compares the rebased line with the line that passed the checks. That check does not find this bug: the line that passed the checks already has the bad version commit.

The reporter asked for a guard that permits only `VERSION`, `CHANGELOG.md` and `changelog/**`. That list is too narrow: `decisions.Apply` renames decision records, and both `decisions.Apply` and `release.Apply` update the links to them in other Markdown files. A better guard compares the diff of the version commit with the set of files that the two `Apply` steps wrote.

Related: [[merge-queue-rebases-bookmarks]], [[renumber-versions-on-merge]], [[jj-error-leaves-visible-commits]].

## Acceptance criteria

- [x] The jj queries of the line run with `--ignore-working-copy`, so that they do not snapshot the working copy. (Changed: the commands that change `@` keep their snapshot. See Notes.)
- [x] Before the version step writes files, and before the checks, the queue checks that `@` has no changes. If `@` has changes, the run stops with an error that lists the paths, and no bookmark moves.
- [x] The queue refuses a version commit whose diff has a path that the version step did not write. The error lists each unexpected path. The run rolls back the line and leaves the bookmark, as a failed check does.
- [x] The git line has the same guard, or the issue records why it does not need one.
- [x] Test: delete a file on disk in the scratch workspace between the duplicate and the version commit. The run fails, and the deletion is in no commit.
- [x] Test: a version commit with one more changed file is refused, and the error names the file.
- [x] An unreleased changelog entry tells about the fix.

## Out of scope

- A check after the run that each landed tree equals the tree of the bookmark plus the version files. The reporter marked it as optional. Create a separate issue if the guards above are not sufficient.
- The cause of the virtiofs errors on the shared jj store.

## Notes

- `hephaestus version assign` only writes files; it does not commit. The reporter asked that it refuse an extra modified file in `@`. That is not correct for a human who runs it in a working copy with other edits. Decide whether `assign` needs a guard at all, for example only a flag that the queue uses. Record the decision here.
- Decided: `assign` gets no guard. It does not commit, and the guard of the queue is on the commit
  ([[0005-a-version-commit-changes-only-the-version-files]]).
- 2026-11-30: `--ignore-working-copy` on `duplicate` and `rebase` is not safe in jj 0.45. Those
  commands rewrite `@`, so the working copy becomes stale, and `jj workspace update-stale` then
  snapshots it at its old operation and reconciles the two operations: a divergent copy of `@` gets
  what is on disk. A test reproduced this, with "reconcile divergent operations" in the operation
  log, as in Polystore. So only the queries skip the snapshot, and `Settle` is a snapshot that must
  find no change.
- 2026-11-30: the checks could leave files in the working copy, and the next version commit took
  them. After checks that pass, the line now rolls back to its tip. A test covers it.

## Resolution

Completed in [[unreleased-version-commit-guard]]. The line settles before the version step and the
checks, each version commit must change only the files that the version step wrote, and what the
checks leave is dropped. See [[0005-a-version-commit-changes-only-the-version-files]].
