# 0004: sisyphus-dash in this repo

- Status: Accepted
- Date: 2026-11-20
- Version: [[unreleased-sisyphus-dash-in-repo]]

## Context

sisyphus-dash is a web dashboard for a sisyphus tracker. It was a repo of its own, with the Go
module `sisyphus-dash`. It ports the issue parser and the check rules of `cmd/sisyphus`, so a change
to those rules needs the same change in the dash. The human asked to move the dash into this repo.

## Decision

- The command is `cmd/sisyphus-dash`, beside the other commands, in the one Go module
  ([[0003-one-go-module-with-the-commands-side-by-side]]).
- Its Go packages are in `internal/dash/`: `server` and `tracker`.
- Its Svelte front end is in `cmd/sisyphus-dash/web/`. `go:embed` reads only files below the
  directory of the package, so the front end must be below `cmd/sisyphus-dash`.
- The dash reads the issue files and never writes them. It does not import the packages of
  sisyphus or of hephaestus.
- Its issues are in `issues/<state>/dash/`.

## Alternatives considered

- **Keep a repo of its own.** A change to the issue format and the matching change to the dash
  cannot land in one change.
- **Put the front end in a top-level `dash/` directory.** `go:embed` cannot read it from
  `cmd/sisyphus-dash`.

## Consequences

- `go vet ./...` and `go test ./...` at the root also check the dash. CI does not check the front
  end ([[check-dash-front-end-in-ci]]).
- The module requires `goldmark` and `yaml.v3`, which only the dash uses.
- A binary from `go install` has no built front end ([[dash-front-end-for-go-install]]).
- The parser can move to a package that both commands use ([[share-the-issue-parser-with-dash]]).
