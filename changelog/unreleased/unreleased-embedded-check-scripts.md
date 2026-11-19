# Unreleased: Embed check scripts in issues and run single checks

- Date: 2026-11-19
- Bookmark: samw/ai/run-checks
- Components: cli, mcp, docs
- Changelog: A `check:` line can link to a script in the new Checks section of an issue, and `run-checks --criterion` and `--check` run single checks.

## Summary

A criterion that needs more than one line links to a script with `check: [[#<script-name>]]`.
The script is a `###` heading in the Checks section at the end of the issue, with one fenced code
block in `sh`, `bash`, `nu`, or `python`. `run-checks` can now run single checks.

## Changes

- `cmd/sisyphus/checks.go`: `parseScripts` and `parseChecks`, script execution from a temporary
  file, `--criterion`, `--check`, and `--verbose`. The text output and the JSON have the number of
  each criterion.
- `cmd/sisyphus/links.go`: the type `fence` follows the fenced code blocks of CommonMark. `links`,
  `lint`, `rename`, `search`, and the section edits use it.
- `search` does not match the code of a check script.
- `edit <name> checks` adds the Checks section to an issue that has none. The template has the
  section.
- `sisyphus lint` reports a missing script, a script without one code block, an unknown language,
  an unclosed fence, and a duplicate or invalid script name.
- `sisyphus-mcp`: `sisyphus_run_checks` takes `check`, `criterion`, and `verbose`.
- Docs: [[sisyphus-run-checks]], [[issue-format#Checks]], and [[sisyphus-lint]].

## Decisions

- [[0031-embed-check-scripts-in-the-issue]]

## Issues

- Closed [[embedded-check-scripts]].
