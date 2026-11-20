# Unreleased: sub-issues as a tree in the Backlog

- Date: 2026-11-20
- Bookmark: samw/ai/backlog-tree-guides
- Components: dash
- Changelog: The Backlog view of the dashboard draws sub-issues as a tree with a guide for each level, shows a hidden parent of a matching sub-issue as a context row, and folds the sub-issues of a parent.

## Summary

Each depth of the Backlog view had the same elbow, so a deep tree was hard to read. A sub-issue
whose parent did not match the filters lost its place in the tree.

## Changes

- `cmd/sisyphus-dash/web/src/lib/tree.js`: `treeRows` builds the rows of a group: the depth, a
  guide for each level, the last sub-issue of each parent, context rows, and folded parents. Its
  tests are in `tree.test.js`.
- `cmd/sisyphus-dash/web/src/views/Backlog.svelte`: the guides join between rows. A context row is
  dimmed, has the label "context", and does not count in the group header. A caret on a parent
  folds its sub-issues.

## Decisions

None.

## Issues

- Closed [[backlog-tree-guides]].

## Notes

The default state filter hides closed issues. A closed middle level now shows as a context row
above its open sub-issues.
