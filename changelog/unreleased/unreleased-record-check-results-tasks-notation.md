# Unreleased: Record check results in Tasks notation on each criterion

- Date: 2026-11-19
- Bookmark: samw/ai/run-checks
- Components: cli, docs
- Changelog: `run-checks` records "passing since" (`✅`), "failing since" (`[failed:: …]`), and `[last-run:: …]` on each criterion, and skips cancelled criteria.

## Summary

`run-checks` keeps the result of each check on the line of its criterion, in Tasks and Dataview
notation, so that an issue tells since when a check passes or fails, and when it last ran.

## Changes

- `cmd/sisyphus/checks.go`: `checkedLine` writes the box, `✅ <date>`, `[failed:: <date>]`, and
  `[last-run:: <date>]`; `readResults` reads them. A criterion can have the status `[/]` or `[-]`.
- `run-checks` skips `[-]`, keeps `[/]` on a failure, and counts changed criterion lines. The
  JSON and `--list` have `in-progress`, `passing-since`, `failing-since`, and `last-run`.
- Docs: [[issue-format#Checks]] and [[sisyphus-run-checks]].

## Decisions

- [[0032-record-check-results-on-the-criterion]]

## Issues

- Closed [[record-check-results-tasks-notation]].
