# 0005: A version commit changes only the files of the version step

- Status: Accepted
- Date: 2026-11-30
- Version: [[unreleased-version-commit-guard]]

## Context

In Polystore, two version commits of the merge queue deleted or reverted code of the bookmarks that
they landed ([[version-commit-carries-unrelated-tree]]). jj snapshots the working copy at the start
of each command. The disk of the scratch workspace was behind `@`, so a snapshot recorded the
missing files as deleted, and `jj commit` put the deletions in the version commit. The checks also
could leave files in the working copy, and the next version commit took them.

## Decision

- Before the version step and before the checks, the line settles: a snapshot of the working copy
  must find no change. If it finds one, the run stops with an error that lists the paths, and no
  bookmark moves.
- The version step knows each file that it writes or removes: `release.Plan.Files` and
  `decisions.Plan.Files`. After the version commit, the line reads what the commit changed. A path
  that is not in that set leaves the bookmark out with the reason `versions`, and the files of the
  report are the unexpected paths. The line rolls back, as for checks that fail.
- After checks that pass, the line rolls back to its tip, which drops what the checks left.
- In jj, the commands that only read run with `--ignore-working-copy`. The commands that change `@`
  (`duplicate`, `commit`, `rebase`, `abandon`) keep their snapshot.
- The git line has the same checks, with `git status` and `git diff-tree`.

## Alternatives considered

- Run `duplicate` and `rebase` with `--ignore-working-copy`, then `jj workspace update-stale`
  before the version step. Rejected: in jj 0.45, `update-stale` snapshots a stale working copy at
  its old operation and reconciles it with the new one. That makes a divergent copy of `@` with what
  is on disk, which is the "reconcile divergent operations" in the operation log of Polystore.
- Permit only `VERSION`, `CHANGELOG.md`, and `changelog/**` in a version commit. Rejected: the
  version step also renames decision records and updates the links to entries and records in other
  Markdown files.
- A guard in `hephaestus version assign`. Rejected: `assign` writes files and does not commit. A
  person can run it in a working copy that has other changes.

## Consequences

- A disk that is behind the VCS stops the run before a commit takes the damage. The run can be
  started again.
- Checks that leave files in the working copy no longer put them in a version commit.
- A check after the run that compares each landed tree with its bookmark is not done. The guard on
  each version commit makes it unnecessary for now.
