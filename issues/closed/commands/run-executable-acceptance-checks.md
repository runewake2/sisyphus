---
title: "Run executable acceptance checks"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, cli, mcp] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-19
closed: 2026-11-19     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver: samw         # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/run-checks # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [run-checks] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {session-id: "72d7e99d-6a34-490b-a30b-b2538043e42c"} # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---
# Run executable acceptance checks

## Summary

Let an acceptance criterion carry a shell command, and add `sisyphus run-checks <issue>` (and a `sisyphus_run_checks` MCP tool). The command runs every check of the issue and ticks each criterion whose check passes. Then an agent spends no tokens on criteria that a script can verify.

## Context

Acceptance criteria are free-text Markdown list items today. sisyphus does not parse the checkboxes: `cmd/sisyphus/cli.go` only recognizes the template placeholder `- [ ] <Condition>`. So an agent must read each criterion, decide how to verify it, run the commands, and tick the boxes by hand with `sisyphus_edit`. That spends tokens on checks that a shell can do with no model, for example `go test ./...`, `test -f docs/x.md`, or `grep -q foo bar.go`.

Proposed syntax: a criterion can carry one indented `check:` line with a code span. sisyphus runs the code span with `sh -c`. Exit status 0 is a pass.

```markdown
- [ ] The CLI builds and its tests pass.
  check: `go test ./cmd/sisyphus/...`
- [ ] The command has a man page.
  check: `test -f docs/sisyphus-run-checks.md`
- [ ] A user can log in once after a password reset, with no loop.
```

The third criterion has no check, so the command does not touch it. The `check:` line stays visible in Obsidian, and the criterion text stays readable as prose.

Name: `run-checks` is preferable to `validate`. `lint` already validates the shape of issue files, and `validate` blurs the two.

Design questions to settle in the work:
- **Working directory.** Upstream, the repo root that holds `issues/` is the default. In a tracker whose issues are in another place than the code, `--dir` must exist. It defaults to the `check-dir` metadata key when that key is set.
- **A failure after a pass.** The recommendation is that `run-checks` sets every checked box to the current result, so a regression clears `[x]`. `--dry-run` reports and writes nothing.
- **Trust.** A `check:` line is arbitrary code execution. The open upstream GitHub intake work ([[github-intake-workflow]]) can put issue text from outside users into the tracker. Checks must not run from an issue that came from intake without a review. At minimum, print each command before it runs, and the MCP tool requires an explicit argument to execute.
- **Limits.** Each check gets a timeout (default 5 minutes, `--timeout`), and the command records the tail of stdout and stderr for each failure.

## Acceptance criteria

- [x] `docs/issue-format.md` defines the `check:` line of a criterion: its position, the code span, `sh -c`, and that exit 0 is a pass.
  check: `grep -q '^## Checks$' docs/issue-format.md`
- [x] `sisyphus run-checks <issue>` runs each check, sets `[x]` for a pass and `[ ]` for a failure, and leaves criteria without a check unchanged.
  check: `go test -count=1 -run 'TestRunChecksSetsEachCheckboxToItsResult|TestRunChecksKeepsAnEditThatHappensWhileTheChecksRun' ./cmd/sisyphus/`
- [x] `run-checks` exits non-zero when one or more checks fail, and `--json` reports the command, exit status, duration, and output tail of each check.
- [x] `--dry-run` runs the checks and writes nothing. `--dir` sets the working directory, else the `check-dir` metadata, else the repo root.
  check: `go test -count=1 -run 'TestRunChecksDryRunChangesNothing|TestRunChecksRunsInTheCheckDirectory' ./cmd/sisyphus/`
- [x] A check that runs longer than `--timeout` is killed, with its children, and counts as a failure.
  check: `go test -count=1 -run TestRunChecksStopsACheckAtTheTimeout ./cmd/sisyphus/`
- [x] The MCP server has `sisyphus_run_checks`, and it runs no command without an explicit `execute: true` argument.
  check: `go test -count=1 -run TestRunChecksRunsOnlyWithExecute ./cmd/sisyphus-mcp/`
- [x] `sisyphus lint` reports a `check:` line that has no code span or that is not under a list item.
  check: `go test -count=1 -run 'TestLintReportsAnInvalidCheckLine|TestParseCriteriaReportsInvalidCheckLines' ./cmd/sisyphus/`
- [x] `docs/sisyphus-run-checks.md` exists, and `docs/commands.md` links to it.
  check: `test -f docs/sisyphus-run-checks.md && grep -q sisyphus-run-checks docs/commands.md`
- [x] The tests pass.
  check: `go test ./...`

## Out of scope

- A `close` gate that refuses to close an issue while a check fails. File it after `run-checks` exists.
- `run-checks --all` across every in-progress issue.
- A sandbox for check commands. The trust rule in Context is the minimum. A sandbox is separate work.

## Notes

2026-11-19: The checks run in `--dir`, else in the `check-dir` metadata, else in the repo root. A field such as a project path is not the default: in a jj repo it can name the default workspace, so a check would test `main` and not the work in the agent's workspace. Run `sisyphus run-checks <name> --dir <workspace>`. The repo lock is not held while checks run; the issue is read again under the lock and each result goes to the criterion with the same command.

## Resolution

Completed in [[unreleased-run-executable-acceptance-checks]]: `sisyphus run-checks`, the `check:` line of a criterion, the lint of check lines, and the MCP tool `sisyphus_run_checks`. See [[0030-run-acceptance-checks-from-the-issue]].
