# Unreleased: a complete issue with one new command

- Date: 2026-12-03
- Bookmark: samw/ai/new-fills-every-section
- Components: cli, mcp
- Changelog: `sisyphus new` fills every section of the issue from flags (`--summary`, `--criteria`, `--out-of-scope`, `--notes`, `-m`), reads a whole body with `--body`, starts the issue with `--start`, and warns about missing tags and template text.

## Summary

An agent makes a complete issue, also a record of work that is already done, with one `sisyphus new`
command or one `sisyphus_new` call, and sees a warning for each required section that it leaves
with template text.

## Changes

- `cmd/sisyphus/cli.go`: the flags `--summary`, `--criteria` (repeatable), `--out-of-scope`,
  `--notes`, `-m`/`--message`, `--body` (a file, or `-` for standard input), and `--start`. The
  help of `new` and `edit` names the other command.
- `cmd/sisyphus/issues.go`: `fillBody` fills the sections, `newBody` checks a whole body, and
  `warnTemplateSections` warns about the Summary, the Context, and the Acceptance criteria. `new`
  also warns when the issue has no tags.
- `cmd/sisyphus-mcp`: `sisyphus_new` takes `start`, `summary`, `criteria` (a list), `outOfScope`,
  `notes`, `message`, and `body`. The server instructions tell an agent to fill the sections in the
  same call.
- `docs/sisyphus-new.md`, `docs/sisyphus-mcp.md`, `docs/agent-guide.md`: the flags, the warnings,
  and examples, also of a record of work that is already done.

## Decisions

- [[0035-new-fills-the-sections-of-the-template]]

## Issues

- Started and closed [[new-complete-issue]].

## Notes

The warnings of `lint`, `close`, and `start` for template text are [[lint-template-placeholders]].
