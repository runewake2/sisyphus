# Unreleased: the merge queue closes the issues that it merges

- Date: 2026-12-02
- Bookmark: samw/ai/merge-queue-queued
- Components: hephaestus
- Changelog: `hephaestus merge-queue` closes each issue that is open or in progress on the line, in the version commit of its bookmark, so that an issue closes when its work merges. `hephaestus queue` broadcasts `bookmark-ready` for a task that is not closed, and the role `implementer` adds its issue to the queue in progress.

## Summary

An implementer gives the merge queue an issue in progress. The issue closes on the line that has its
work, after the line passes the checks. Work that a run leaves out keeps its issue in progress.

## Changes

- `internal/hephaestus/mergequeue`: the close of the issues of a bookmark in its version commit, with
  a note, and `closed` in the report of each merged bookmark. The queue keeps the state of each
  issue.
- `internal/hephaestus/watch`: `Ready`, the `bookmark-ready` notice of work that is not closed.
- `cmd/hephaestus`: `queue` broadcasts `bookmark-ready` for a task that is not closed, and has the
  flag `--onto`. `merge-queue` prints the closed issues.
- `hephaestus/roles/implementer.md`: write the Resolution and add the issue to the queue, without a
  close.
- `hephaestus/roles/merge-queue.md`: the close is an output.

## Decisions

- [[0007-the-merge-queue-closes-the-issues-that-it-merges]]

## Issues

- Closed [[merge-queue-closes-issues]].
