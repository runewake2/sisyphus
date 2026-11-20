# Unreleased: shared parser packages

- Date: 2026-11-20
- Bookmark: samw/ai/share-parser-libraries
- Components: cli, issue-files, hephaestus, dash
- Changelog: The rules that read issue files, Markdown, wikilinks, and acceptance checks are in internal packages that sisyphus, the dash, and hephaestus share. The dash finds issues and reports their problems as sisyphus does.

## Summary

The parser of issue files, the Markdown and wikilink rules, the check rules, and the issue index
move from `package main` of `cmd/sisyphus` to internal packages. The dash and hephaestus use them
instead of their copies.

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
- `internal/issues`: the `Index` of a tracker (`NewIndex`, `All`, `Exact`, `Matches`, `Match`,
  `Canonical`, `Document`, `Header`, `Cached`, `Preload`, and a `Trace` hook), `File`, `States`,
  `Name`, `ValidName`, `FilePath`, `ParseDependsOn`, and `FormatDependsOn`, and the rules
  `OpenDependencies`, `IsBlocked`, and `ParentsWithOpenSubIssues`.
- `internal/wikilink`: `Rename`, which hephaestus uses to change the links of a renamed file.
  `internal/hephaestus/wikilink` is gone. A rename now follows the rules of code blocks of
  CommonMark, as `sisyphus lint` does: a link inside a block of four backticks that holds three
  backticks does not change.
- `cmd/hephaestus`: the boundary test allows the file format packages
  (`TestHephaestusAndSisyphusShareOnlyTheFileFormatPackages`), and checks `cmd/sisyphus-dash` too.
- `cmd/sisyphus`: uses the packages.
- `internal/dash/tracker`: reads the issues with `internal/issues`, `internal/issuefile`,
  `internal/wikilink`, and `internal/checks`, and has no copy of their rules. The dash now finds an
  issue by the end of its full name and without regard to case, as sisyphus does. It shows the
  frontmatter problems of `sisyphus lint`, and it reads a frontmatter value only on its own line,
  as sisyphus does: a YAML map over more than one line is a problem. An issue always sends a list of
  tags. The module no longer requires `gopkg.in/yaml.v3`.
- `internal/issues`: `Problems`, the frontmatter problems that `sisyphus lint` reports, with
  `Priorities`, `Efforts`, and `Resolutions`, and `OpenDirectory` for an issues directory with
  another name. `internal/checks`: `ValidScriptName`. `internal/wikilink`: `Pattern`. The tests of the parser are in their packages.

## Decisions

- [[0005-shared-parser-packages-in-internal]]
- [[0006-hephaestus-uses-the-shared-file-format-packages]]

## Issues

- Started [[share-parser-libraries]].
- Closed [[markdown-and-issuefile-packages]], [[wikilink-package]], [[checks-package]], and
  [[issues-index-package]], [[hephaestus-uses-wikilink-package]], and
  [[dash-uses-shared-parser]].

## Notes

The work is based on `samw/ai/dashboard-command`, at the top of the unlanded work on
`run-checks` and the dash.
