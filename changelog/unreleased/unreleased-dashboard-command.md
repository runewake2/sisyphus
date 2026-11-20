# Unreleased: sisyphus dashboard

- Date: 2026-11-20
- Bookmark: samw/ai/dashboard-command
- Components: cli, dash
- Changelog: `sisyphus dashboard [--port <port>]` serves the web dashboard of the issues of the current repo on 127.0.0.1. sisyphus-dash keeps a groups file for each tracker.

## Summary

The dashboard now works with any sisyphus repo. `sisyphus dashboard` runs `sisyphus-dash` for the
repo of the current directory.

## Changes

- `cmd/sisyphus`: the command `dashboard`, with the flag `--port` (default 8484). The docs page is
  [[sisyphus-dashboard]].
- `internal/dash/server`: `GroupsPath` gives each tracker its own groups file, below
  `~/.config/sisyphus-dash/groups/`.
- `cmd/sisyphus-dash`: the default of `-groups` is the groups file of the tracker. The Makefile has
  the target `install`.

## Decisions

- [[0034-dashboard-runs-sisyphus-dash]]

## Issues

- Closed [[sisyphus-dashboard-command]].

## Notes

The work is based on `samw/ai/sisyphus-dash-in-repo`, which moves the dashboard into this repo.
