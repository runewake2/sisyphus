# 0033: run-checks on Windows

- Status: Accepted
- Date: 2026-11-20
- Version: [[unreleased-run-checks-on-windows]]

## Context

[[0030-run-acceptance-checks-from-the-issue]] runs a check command with `sh -c`, and
[[0031-embed-check-scripts-in-the-issue]] runs a python script with `python3`. Windows usually has
neither on `PATH`. A timeout killed only the shell of a check on Windows, so the children of the
check, for example the test binaries of `go test`, continued to run.

## Decision

- Check commands keep the syntax of `sh` on every platform, so one issue works on every machine.
- On Windows, sisyphus finds `sh` and `bash` on `PATH`, else below the directory of Git for
  Windows, next to `git.exe`. It ignores `C:\Windows\System32\bash.exe`, which runs in WSL.
- `python` is `py -3` on Windows, else `python3` or `python`. On every platform, `python` is the
  fallback of `python3`. sisyphus ignores the aliases in `Microsoft\WindowsApps`, which open the
  Microsoft Store.
- On Windows, a check starts suspended, goes into a job object, and then runs. A cancel ends the
  job, with every process in it.

## Alternatives considered

- **Run check commands with `cmd.exe /C` on Windows.** The same check line would mean another
  thing on each platform, and most checks use `sh` syntax such as `!`, `test`, and `$(…)`.
- **`taskkill /T` on a cancel.** It finds children by their parent, so it misses a child whose
  parent already stopped.
- **Assign the job after the start, without a suspended start.** A child that starts before the
  assignment is outside the job.

## Consequences

- A Windows machine needs Git for Windows, or another `sh`, for check commands.
- CI runs the tests of run-checks on Windows, in the job `run-checks-windows`.
- The module requires `golang.org/x/sys` directly.
