# Unreleased: run-checks lists the manual criteria

- Date: 2026-11-19
- Bookmark: samw/ai/run-checks-manual-list
- Components: cli, mcp, docs
- Changelog: After the checks, `run-checks` prints "Manual Checks Required:" and the criteria without a check.

## Summary

A run of every check ends with "Manual Checks Required:" and one line for each criterion without a
check, with its number and its checkbox. These criteria need a human or an agent to evaluate them.

## Changes

- `cmd/sisyphus/checks.go`: the report has `manual-criteria`, and the text output prints the list
  after the summary. `--list`, `--criterion`, and `--check` print no list.
- `sisyphus-mcp`: the description of `sisyphus_run_checks` names `manual-criteria`.
- Docs: [[sisyphus-run-checks]].
