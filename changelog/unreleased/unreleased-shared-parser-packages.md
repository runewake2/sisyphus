# Unreleased: shared parser packages

- Date: 2026-11-20
- Bookmark: samw/ai/share-parser-libraries
- Components: cli, issue-files
- Changelog: The rules that read issue files, Markdown, wikilinks, and acceptance checks are in internal packages that every command of the repo can use. The behavior does not change.

## Summary

The parser of issue files and the Markdown rules move from `package main` of `cmd/sisyphus` to
internal packages, so that the dash and hephaestus can use the same rules.

## Changes

- `internal/markdown`: `SplitLines`, `OutsideCodeFences`, `Fence`, `Headings`, `HeadingLevel`,
  `HeadingPattern`, `Section`, `SectionBounds`, and `ReplaceSection`.
- `internal/issuefile`: `Document` with `Parse`, `Load`, `LoadHeader`, `Get`, `Set`, `Render`,
  `Lines`, and `Save`; `ParseField`, `Quote`, `Unquote`, `ParseList`, `FormatList`,
  `ParseMetadata`, `FormatMetadata`, and `WriteFileAtomically`.
- `internal/wikilink`: `Parse`, `Target`, `Find`, `Rewrite`, `TrimMarkdownExtension`, and the `Set`
  of candidate files with `Match`, `Lookup`, and `All`. `sisyphus rename` rewrites links with
  `Rewrite`.
- `internal/checks`: `Parse`, `ParseCriteria`, `ParseScripts`, `ReadResults`, `CheckedLine`,
  `CodeSpan`, `Languages`, and the types `Criterion`, `Script`, `Results`, and `Problem`.
  `run-checks` keeps the runner, and a test keeps its interpreters and `Languages` the same.
- `cmd/sisyphus`: uses the packages. The tests of the parser are in their packages.

## Decisions

- [[0005-shared-parser-packages-in-internal]]

## Issues

- Started [[share-parser-libraries]].
- Closed [[markdown-and-issuefile-packages]], [[wikilink-package]], and [[checks-package]].

## Notes

The work is based on `samw/ai/dashboard-command`, at the top of the unlanded work on
`run-checks` and the dash.
