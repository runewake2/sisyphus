---
title: "Record check results in Tasks notation on each criterion"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, cli]   # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-19
closed: 2026-11-19     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver: samw         # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/run-checks # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [run-checks] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {session-id: "72d7e99d-6a34-490b-a30b-b2538043e42c"} # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from: "[[embedded-check-scripts]]" # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---
# Record check results in Tasks notation on each criterion

## Summary

<One or two sentences. Tell what must change and why.>

## Context

`sisyphus run-checks` (bookmark samw/ai/run-checks) sets each checkbox to the result of its check, and an empty box means "failed" or "never ran". Design, agreed with the human on 2026-11-19: record the result on the criterion line itself, so that all information stays in the issue.

- Pass: `[x]` and the Tasks done date `✅ YYYY-MM-DD`, the date that the check started to pass. A pass of a check that passed before keeps its date.
- Fail: the box is not ticked, and a Dataview field `[failed:: YYYY-MM-DD]` holds the date that the check started to fail. `❌` is not used, because it is the Tasks cancelled date.
- Each run sets `[last-run:: YYYY-MM-DD]`, a date with no time, so that a second run on the same day writes nothing.
- The Dataview fields go before the Tasks fields, because Tasks reads its emoji fields only at the end of the line.
- Custom statuses of a common Tasks setup: `[-]` (cancelled) is skipped: it does not run, does not count, and keeps its line. `[/]` (in progress) becomes `[x]` on a pass, and stays `[/]` with `[failed:: …]` on a failure.
- Dates are local dates of the command.
- The criterion text that sisyphus shows leaves out these fields.

## Acceptance criteria

- [x] A pass writes `[x]` and `✅ <date>`, a failure writes `[failed:: <date>]`, each run writes `[last-run:: <date>]` before the Tasks fields, and an unchanged result keeps its date. [last-run:: 2026-11-19] ✅ 2026-11-19
  check: `go test -count=1 -run TestCheckedLineRecordsEachResult ./cmd/sisyphus/`
- [x] A second run on the same day with the same result does not write the file. [last-run:: 2026-11-19] ✅ 2026-11-19
  check: `go test -count=1 -run TestRunChecksWritesNothingWhenARunOnTheSameDayHasTheSameResult ./cmd/sisyphus/`
- [x] `[-]` criteria do not run and do not change, and `[/]` stays on a failure. [last-run:: 2026-11-19] ✅ 2026-11-19
  check: `go test -count=1 -run 'TestRunChecksSkipsCancelledCriteria|TestCheckedLineRecordsEachResult/in_progress' ./cmd/sisyphus/`
- [x] The text of a criterion leaves out the result fields, and `--list` and the JSON show them. [last-run:: 2026-11-19] ✅ 2026-11-19
  check: `go test -count=1 -run 'TestParseCriteriaReadsStatusesAndResults|TestRunChecksListShowsTheResultsOfTheLastRun' ./cmd/sisyphus/`
- [x] `docs/issue-format.md` describes the notation. [last-run:: 2026-11-19] ✅ 2026-11-19
  check: `grep -q '\[last-run:: <date>\]' docs/issue-format.md && grep -q 'failed:: <date>' docs/sisyphus-run-checks.md`
- [x] The tests pass. [last-run:: 2026-11-19] ✅ 2026-11-19
  check: `go test ./...`

## Out of scope

<List related work that this issue does not include. Create a separate issue for each item that someone must do later.>

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-record-check-results-tasks-notation]]: `run-checks` keeps `✅ <date>`, `[failed:: <date>]`, and `[last-run:: <date>]` on each criterion, skips `[-]`, and keeps `[/]` on a failure. See [[0032-record-check-results-on-the-criterion]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
