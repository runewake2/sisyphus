# 0005: Shared parser packages in internal/

- Status: Accepted
- Date: 2026-11-20
- Version: [[unreleased-shared-parser-packages]]

## Context

The rules that read the files of a tracker were unexported code in `package main` of
`cmd/sisyphus`: the frontmatter and the body of an issue file, the structure of Markdown, wikilinks,
and check lines. A program that is not `cmd/sisyphus` could not import them. So
`internal/dash/tracker` and `internal/hephaestus/wikilink` copied them, and each copy can differ
from the rules of `sisyphus lint`. The human asked to share the parser and the wikilink resolver.

## Decision

- The shared code is in packages below `internal/`, in the one module
  ([[0003-one-go-module-with-the-commands-side-by-side]]). Each package has one subject:
  - `internal/markdown`: lines, fenced code blocks, headings, and sections.
  - `internal/issuefile`: the frontmatter and the body of an issue file, its values, and the atomic
    write.
  - `internal/wikilink`: the parse of a wikilink, the scan outside code, and the match rules.
  - `internal/checks`: criteria, check lines, scripts, and result fields.
  - `internal/issues`: the issues of a tracker, their names, and the ready and blocked rules.
- The commands keep their own flags, output, and file walks. A package reads and writes text and
  files, and it does not print.
- A package does not know about agents or about a particular repo.
- The packages are internal, so their API can change in the same change as its callers.

## Alternatives considered

- **Public packages.** Other Go programs could use them, but each exported name would be a
  compatibility promise. A move from `internal/` to a public path stays possible.
- **One package for all the rules.** The dash and hephaestus need different parts, and a package
  with one subject is easier to test.

## Consequences

- `cmd/sisyphus`, `cmd/sisyphus-dash`, and the dash packages use the same rules as `sisyphus lint`.
- The tests of a rule are in its package, without a test repo.
- hephaestus can use them only after a decision that changes the boundary of
  [[0003-one-go-module-with-the-commands-side-by-side]] ([[hephaestus-uses-wikilink-package]]).
