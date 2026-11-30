# Unreleased: a version commit of the merge queue changes only the version files

- Date: 2026-11-30
- Bookmark: samw/ai/version-commit-guard
- Components: hephaestus
- Changelog: `hephaestus merge-queue` no longer puts files that are missing on disk, or files that the checks left, in a version commit. The run stops if the scratch working copy has changes before the version step, and leaves a bookmark out with the reason `versions` if its version commit changes a file that the version step did not write.

## Summary

In Polystore, two version commits of the merge queue deleted code of the bookmarks that they
landed: a jj snapshot recorded files that were missing on disk as deleted. The merge queue now
checks the working copy before the version step and checks each version commit after it.

## Changes

- `internal/hephaestus/mergequeue`: the line has `Settle`, which fails if the working copy has
  changes. `CommitFiles` gets the files of the version step, and refuses a commit that changes
  another file. After checks that pass, the line rolls back to its tip. The jj queries run with
  `--ignore-working-copy`.
- `internal/hephaestus/release` and `internal/hephaestus/decisions`: `Plan.Files` returns the paths
  that `Apply` writes or removes.

## Decisions

- [[0005-a-version-commit-changes-only-the-version-files]]

## Issues

- Closed [[version-commit-carries-unrelated-tree]].
