# Unreleased: Warn when an issue closes with criteria that do not hold

- Date: 2026-12-03
- Bookmark: samw/ai/close-waits-for-checks
- Components: cmd/sisyphus, docs
- Changelog: `close` warns about each acceptance criterion that is not ticked, with the date of a failed check.

## Summary

A close with the resolution `completed` warns about each acceptance criterion that is not ticked.
It reads the checkboxes and does not run the checks.

## Changes

- `cmd/sisyphus/criteria.go`: `warnUnmetCriteria` reads the criteria of the issue, and warns about
  the checks that failed or are not ticked, and about the criteria without a check that are not
  ticked. `close` and `update <name> closed` call it. `abandon` does not.
- `docs/sisyphus-close.md` and `docs/sisyphus-update.md` tell about the warnings.

## Decisions

- [[0035-warn-on-close-with-unmet-criteria]]

## Issues

- [[close-waits-for-passing-checks]]: started and closed.

## Notes

The work is based on samw/ai/backlog-tree-guides, which has run-checks. The decision is Proposed:
a human must decide if a warning is enough, or if the close must refuse.
