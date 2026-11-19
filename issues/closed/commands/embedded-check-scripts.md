---
title: "Embed check scripts in issues and run single checks"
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
deferred-from: "[[run-executable-acceptance-checks]]" # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---
# Embed check scripts in issues and run single checks

## Summary

<One or two sentences. Tell what must change and why.>

## Context

`sisyphus run-checks` (bookmark samw/ai/run-checks) runs one-line `check:` commands. Some criteria need a longer script. Design, agreed with the human on 2026-11-19:

- A criterion refers to a script by a heading link: `check: [[#claims-survive-restart]]`. The script is a `###` heading with that name in a `## Checks` section at the bottom of the issue, with exactly one fenced code block below it.
- The fence language selects the interpreter from an allowlist: `sh`, `bash`, `nu`, `python` (python3). Lint reports another language. sisyphus writes the script to a temporary file and runs `<interpreter> <file>` in the check directory.
- `run-checks --check <name>` runs only that script, and `--criterion <n>` runs only the nth item of the Acceptance criteria (counting items without a check). Both repeat. Only the selected checkboxes change.
- `--list` shows the number of each item and, for a script, its name, language, and line count; `--list --verbose` prints the script.
- The template has a `## Checks` section with a placeholder, and `sisyphus edit <name> checks` creates the section at the end of an issue that has none.
- Fence detection follows CommonMark: a fence closes only with the same character and at least the same length, so a script can hold a shorter fence.
- The MCP tool `sisyphus_run_checks` takes `check` and `criterion`.

A dashboard can show the scripts; that is separate work.

## Acceptance criteria

- [x] A criterion with `check: [[#name]]` runs the script under `### name` in `## Checks`, with the interpreter of its fence language.
  check: [[#script-runs-with-its-interpreter]]
- [x] `--check <name>` and `--criterion <n>` run only the selected checks, and change only their checkboxes.
  check: `go test -count=1 -run 'TestRunChecksSelects' ./cmd/sisyphus/`
- [x] `sisyphus lint` reports a missing script, a script without one fenced block, an unknown language, and a duplicate or invalid script name.
  check: `go test -count=1 -run 'TestParseScriptsReports|TestLintReportsScriptProblems' ./cmd/sisyphus/`
- [x] A fence closes only with the same character and at least the same length.
  check: `go test -count=1 -run 'TestOutsideCodeFences' ./cmd/sisyphus/`
- [x] `sisyphus edit <name> checks <text>` creates the Checks section in an issue that has none, and the template has the section.
  check: `go test -count=1 -run 'TestEditCreatesTheChecksSection' ./cmd/sisyphus/ && grep -q '^## Checks$' cmd/sisyphus/kit/issues/TEMPLATE.md.tmpl`
- [x] The MCP tool `sisyphus_run_checks` takes `check` and `criterion`.
  check: `go test -count=1 -run 'TestRunChecksRunsOnlyWithExecute|TestRunChecksSelectsOverMCP' ./cmd/sisyphus-mcp/`
- [x] The tests pass.
  check: `go test ./...`

## Out of scope

<List related work that this issue does not include. Create a separate issue for each item that someone must do later.>

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-embedded-check-scripts]]: script checks in the Checks section, `run-checks --criterion`, `--check`, and `--list --verbose`, CommonMark fences in every parser, and the lint of scripts. See [[0031-embed-check-scripts-in-the-issue]].

## Checks

### script-runs-with-its-interpreter

Build sisyphus, give a new issue a Python script check, and run it. The script holds a fence of
three backticks, so its own fence has four.

````sh
set -e
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/" ./cmd/sisyphus
mkdir "$work/repo"
"$work/sisyphus" init --dir "$work/repo" >/dev/null 2>&1
"$work/sisyphus" -C "$work/repo" new fix-login-bug >/dev/null
"$work/sisyphus" -C "$work/repo" edit -- fix-login-bug "acceptance criteria" "- [ ] Python runs.
  check: [[#python-runs]]" >/dev/null
printf '### python-runs\n\n```python\nimport sys\nsys.exit(0 if sys.version_info[0] == 3 else 1)\n```\n' |
  "$work/sisyphus" -C "$work/repo" edit fix-login-bug checks - >/dev/null
"$work/sisyphus" -C "$work/repo" run-checks fix-login-bug >/dev/null
grep -q -- '- \[x\] Python runs.' "$work/repo/issues/open/fix-login-bug.md"
````

