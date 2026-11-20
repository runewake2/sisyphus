# Unreleased: run-checks on Windows

- Date: 2026-11-20
- Bookmark: samw/ai/run-checks-windows
- Components: cli
- Changelog: `sisyphus run-checks` works on Windows: it finds `sh` and `bash` in Git for Windows, runs python with `py -3`, and a timeout stops the children of a check.

## Summary

`run-checks` found no interpreter on most Windows machines, and a timeout left the children of a
check alive. Both work now.

## Changes

- `cmd/sisyphus/checks.go`: `findInterpreter` selects the interpreter of a check for each platform.
  The fallback of `python3` is `python`.
- `cmd/sisyphus/checks_windows.go`: a check runs in a job object. `checks_unix.go` keeps the
  process group.
- `.github/workflows/ci.yml`: the job `run-checks-windows`.
- [[sisyphus-run-checks]]: the behavior on Windows.

## Decisions

- [[0033-run-checks-on-windows]]

## Issues

- Closed [[run-checks-on-windows]].

## Notes

The work is based on `samw/ai/run-checks-manual-list`, which has `run-checks`. The Windows code
builds and passes `go vet` for Windows. Only CI runs it on Windows.
