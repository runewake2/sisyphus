# Unreleased: sisyphus-dash moves into the repo

- Date: 2026-11-20
- Bookmark: samw/ai/sisyphus-dash-in-repo
- Components: dash, repo
- Changelog: The web dashboard `sisyphus-dash` is now in this repo, as `cmd/sisyphus-dash` and `internal/dash/`.

## Summary

The web dashboard for a sisyphus tracker moves from its own repo into this repo and its Go module.
Its behavior does not change.

## Changes

- `cmd/sisyphus-dash`: the command, its Makefile, its README, and the Svelte front end in `web/`.
- `internal/dash/server` and `internal/dash/tracker`: the server and the issue parser of the dash.
- `go.mod`: the module requires `github.com/yuin/goldmark` and `gopkg.in/yaml.v3`.
- [[CONTRIBUTING]]: the issue directory `dash/`.
- `README.md`: a section on the dashboard.

## Decisions

- [[0004-sisyphus-dash-in-this-repo]]

## Issues

- Closed [[move-sisyphus-dash-into-repo]].
- Created [[check-dash-front-end-in-ci]], [[dash-front-end-for-go-install]],
  [[share-the-issue-parser-with-dash]], and [[remove-machine-defaults-from-dash]].

## Notes

The code comes from the commit d7ba1067 of the sisyphus-dash repo, the bookmark
`samw/ai/dashboard-activity`. That repo has the history of the code before the move.
