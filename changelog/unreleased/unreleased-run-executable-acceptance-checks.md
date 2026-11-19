# Unreleased: Run executable acceptance checks

- Date: 2026-11-19
- Bookmark: samw/ai/run-checks
- Components: cli, mcp, docs
- Changelog: `sisyphus run-checks` runs the `check:` commands of an issue's acceptance criteria and ticks the criteria that pass; `sisyphus_run_checks` gives it to agents.

## Summary

An acceptance criterion can have a `check:` line with a shell command. `sisyphus run-checks` runs
the commands and sets each checkbox to the result, so an agent spends no tokens on criteria that a
script can verify.

## Changes

- `cmd/sisyphus/checks.go`: the `check:` line parser, the `run-checks` command, `--list`,
  `--dry-run`, `--dir`, `--timeout`, and `--json`. Each check runs in its own process group
  (`checks_unix.go`).
- `sisyphus lint` reports a `check:` line that is not below a checkbox item, that is a second
  check of one item, or that does not hold exactly one command in backticks.
- `sisyphus-mcp`: the tool `sisyphus_run_checks`, which runs the checks only with `execute: true`.
  Its run gets one hour, and an interrupt before the kill, so that the checks stop with it. The
  instructions of the server tell the agent to run the checks.
- The template tells how to add a check to a criterion.
- Docs: [[sisyphus-run-checks]], [[issue-format#Checks]], [[sisyphus-lint]], [[sisyphus-mcp]],
  [[agent-guide]], and [[commands]]. The help group "Check names and links" is now "Check issues,
  names, and links".

## Decisions

- [[0030-run-acceptance-checks-from-the-issue]]

## Issues

- Closed [[run-executable-acceptance-checks]].

## Notes

- `run-checks --all`, a close that waits for the checks, and a sandbox for the commands are not
  part of this change.
