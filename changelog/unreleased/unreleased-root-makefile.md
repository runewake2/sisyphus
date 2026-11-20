# Unreleased: one Makefile for every command

- Date: 2026-11-20
- Bookmark: samw/ai/root-makefile
- Components: repo, dash
- Changelog: A Makefile at the root builds, installs, and tests sisyphus, sisyphus-mcp, hephaestus, and sisyphus-dash, with the front end of the dashboard.

## Summary

The Makefile of `cmd/sisyphus-dash` moves to the root of the repo, and builds every command of the
three projects.

## Changes

- `Makefile`: `build` (the default) builds the four commands into `.bin/`. `install` runs
  `go install` for each of them, after the front end. `test` runs `go test ./...` and the checks of
  the front end. `dashboard` builds and serves the dashboard of this repo. `dev` serves the API for
  this repo with the Vite dev server. `clean` removes `.bin/` and the built front end. The front end
  installs with `npm ci`.
- `cmd/sisyphus-dash/Makefile` and `cmd/sisyphus-dash/.gitignore` are gone; the root `.gitignore`
  ignores `/.bin/`.
- `README.md`: the section "Build from source". The dash README, [[sisyphus-dashboard]], and the
  error of `sisyphus dashboard` without `sisyphus-dash` name the root Makefile.

## Decisions

None.

## Issues

- Closed [[root-makefile-for-all-commands]].

## Notes

`make dev` serves the issues of this repo. The dash Makefile served `~/notes/issues`.
