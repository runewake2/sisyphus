# 0006: hephaestus uses the shared file format packages

- Status: Accepted
- Date: 2026-11-20
- Version: [[unreleased-shared-parser-packages]]

## Context

[[0003-one-go-module-with-the-commands-side-by-side]] put the commands in one module, and kept a
boundary with a test: `cmd/hephaestus` imports only `internal/hephaestus/...`. So
`internal/hephaestus/wikilink` copied the wikilink scanner of sisyphus, with another rule for code
blocks than `sisyphus lint`. [[0005-shared-parser-packages-in-internal]] moved the rules of the file
formats to internal packages. The human allowed hephaestus to use the parser and the wikilink
packages.

## Decision

- The repo has one Go module, `github.com/runewake2/sisyphus`. The commands are side by side:
  `cmd/sisyphus`, `cmd/sisyphus-mcp`, `cmd/sisyphus-dash`, and `cmd/hephaestus`. The packages of
  hephaestus are in `internal/hephaestus/<package>`, and its docs and role files are in
  `hephaestus/`.
- hephaestus can import the packages of the file formats: `internal/markdown`,
  `internal/issuefile`, and `internal/wikilink`. They read and write text, and they know nothing
  of issues as work.
- hephaestus reads and changes issues only through the `sisyphus` command. It does not import
  `internal/issues`, `internal/checks`, or a `cmd/` package of sisyphus.
- sisyphus knows nothing of agents ([[0029-sisyphus-does-not-manage-agents]]): no command of
  sisyphus, and not the dash, imports `internal/hephaestus/...`.
- `TestHephaestusAndSisyphusShareOnlyTheFileFormatPackages` in `cmd/hephaestus` checks both rules.
- The checks are one: `gofmt -l .`, `go vet ./...`, and `go test ./...` at the root, also in CI,
  `repo-check`, and the merge queue.

## Alternatives considered

- **Keep the copy in hephaestus.** Its rule for code blocks already differed from the rule of
  `sisyphus lint`, so a rename could change a link that lint does not see.
- **Let hephaestus import every shared package.** hephaestus could then change issues without the
  `sisyphus` command, and its claims and locks.

## Consequences

- `internal/hephaestus/wikilink` is gone. `wikilink.Rename` changes the links of a renamed file, with
  the rules of code blocks of CommonMark.
- A change to a file format package can change hephaestus too, so the tests of both run.
