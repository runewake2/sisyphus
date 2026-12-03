# Unreleased: lint only the selected files

- Date: 2026-12-03
- Bookmark: samw/ai/lint-changed-files
- Components: cli, mcp
- Changelog: `sisyphus lint` takes paths, issue names, and `--changed-since <rev>`, and reports only the problems of the selected files; `sisyphus_lint` takes `paths` and `changedSince`.

## Summary

An agent can lint only the files of its work, so the problems of the rest of the repo do not hide
its own problems.

## Changes

- `cmd/sisyphus/lintscope.go`: the selection of files from paths, directories, issue names, and the
  files that jj or git reports as changed since a revision.
- `cmd/sisyphus/lint.go`: `lintRepo` takes a scope, reports only the problems of the selected files,
  and reports a cycle on its first selected issue. The result has `selected`, `repo-issues`, and
  `repo-documents`.
- `cmd/sisyphus/cli.go`, `cmd/sisyphus/help.go`: `lint [<path>...] [--changed-since <rev>]`.
- `cmd/sisyphus-mcp/tools.go`, `cmd/sisyphus-mcp/main.go`: `sisyphus_lint` takes `paths` and
  `changedSince`, and the instructions tell an agent to lint the issue that it closed.
- `docs/sisyphus-lint.md`, `docs/sisyphus-mcp.md`, `docs/commands.md`, `docs/agent-guide.md`.

## Decisions

- [[0035-lint-reports-on-selected-files]]

## Issues

- Started and closed [[lint-changed-files]].

## Notes

The work is based on the bookmark `samw/ai/backlog-tree-guides`, because that stack holds the
`internal/` packages that lint uses.
