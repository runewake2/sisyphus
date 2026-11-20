---
title: "Make sisyphus run-checks work on Windows"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [bug, cli]       # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/run-checks-windows # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [run-checks-windows] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Make sisyphus run-checks work on Windows

## Summary

Make run-checks find its interpreters on Windows, and stop the children of a check at a timeout.

## Context

On Windows, run-checks ran a check command with sh -c and a python script with python3, which are usually not on PATH. A timeout killed only the shell of the check, because checks_windows.go did nothing.

## Acceptance criteria

- [x] On Windows, sh and bash come from PATH or from Git for Windows, and never from WSL. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run "TestFindInterpreterOnWindowsFindsTheShellOfGit|TestFindInterpreterOnWindowsSkipsTheStoreAliasAndWSL" ./cmd/sisyphus/`
- [x] On Windows, python is py -3, and never the alias of the Microsoft Store. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run "TestFindInterpreterOnWindowsPrefersThePyLauncher|TestFindInterpreterOnWindowsSkipsTheStoreAliasAndWSL" ./cmd/sisyphus/`
- [x] Without sh, a check fails with a message that tells what to install. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestFindInterpreterOnWindowsWithoutShTellsHowToInstallIt ./cmd/sisyphus/`
- [x] The Windows code builds and passes go vet. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `GOOS=windows go vet ./cmd/sisyphus/`
- [x] A timeout still stops the children of a check. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestRunChecksStopsACheckAtTheTimeout ./cmd/sisyphus/`
- [x] CI runs the tests of run-checks on Windows. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `grep -q "runs-on: windows-latest" .github/workflows/ci.yml`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- The rest of the test suite on Windows. Only the tests of run-checks run there.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-run-checks-on-windows]]. See [[0033-run-checks-on-windows]]. Only CI runs the Windows code on Windows.

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
