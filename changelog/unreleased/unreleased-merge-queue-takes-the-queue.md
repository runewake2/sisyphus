# Unreleased: the merge queue takes the tasks that wait in a queue

- Date: 2026-12-02
- Bookmark: samw/ai/merge-queue-queued
- Components: hephaestus
- Changelog: `hephaestus queue <task>...` adds tasks to a queue that every workspace of the repo sees. The role `implementer` adds its task when it closes the issue. `hephaestus merge-queue --queued` takes every task that waits, and the role `merge-queue` now runs with `--queued --batch 8` on a request or a schedule, so that up to 8 bookmarks with no conflicts share one run of the checks.

## Summary

The merge queue could test a batch of bookmarks together, but each request had its own run, and the
role used no batch. Now the work that waits goes into one run, and many small changes no longer each
cost a full run of the checks.

## Changes

- `internal/hephaestus/mergequeue`: the queue, `merge-queue.json` in the shared hephaestus
  directory, with a lock for each change.
- `cmd/hephaestus`: the command `queue`, and the flag `--queued` of `merge-queue`. A message with no
  tasks takes only the queue.
- `hephaestus/roles/merge-queue.md`: `--queued --batch 8`, and the trigger `schedule`.
- `hephaestus/roles/implementer.md`: add the issue to the queue after the close.

## Decisions

- [[0006-the-merge-queue-takes-the-tasks-of-a-queue]]

## Issues

- Closed [[merge-queue-takes-the-queue]].

## Notes

Each task that a run merges or leaves out leaves the queue, so a task that fails does not cost the
checks of each later run. Add it again after a fix.
