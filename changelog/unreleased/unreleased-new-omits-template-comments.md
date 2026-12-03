# Unreleased: new issues omit the field comments of the template

- Date: 2026-12-03
- Bookmark: samw/ai/new-omits-template-comments
- Components: cli, issue-files
- Changelog: `sisyphus new` leaves the comment after each field of the template out of the new issue.

## Summary

Each new issue repeated the comment of every field of the template. A new issue now has only the
fields and their values in its frontmatter.

## Changes

- `cmd/sisyphus/issues.go`: `newIssue` removes the inline comment of each frontmatter line of the
  template with `withoutFieldComment`.
- `docs/sisyphus-new.md` and `docs/issue-format.md` describe the behavior.
- The tests of `depends-on`, `parent`, `remote`, and `update` no longer expect comments in a new
  issue. `TestUpdateKeepsInlineCommentsAndTheBody` writes a comment into an issue, and checks that
  an update keeps it in its column.

## Decisions

- [[0035-new-issues-omit-field-comments]]

## Issues

- Created, started, and closed [[new-omits-template-comments]].

## Notes

Existing issue files keep their comments. This repo does not remove them.
