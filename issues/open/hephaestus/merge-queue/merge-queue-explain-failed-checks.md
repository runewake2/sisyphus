---
title: "Tell why the checks of a merge-queue run failed"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [bug, merge-queue] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-30
closed:                # YYYY-MM-DD. Set this only when state is closed.
owner:                 # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark:              # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: []         # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Tell why the checks of a merge-queue run failed

## Summary

When a bookmark fails the checks, the merge queue must tell the command that failed, the last lines
of its output, and the path of a full log that stays after the scratch workspace is gone.

## Context

Feedback from an agent in Polystore, 2026-11-30, one of the three most costly problems there. The
report said `checks: the checks failed after it merged:` with nothing after it.

`queue.merge` in `internal/hephaestus/mergequeue/mergequeue.go` makes the detail from
`tail(output, 30)` of `runChecks`. The output can be empty, for example when the checks print
nothing before a timeout or a kill, and the detail then ends at the colon. The output is in the
scratch workspace only while the run lasts. Find out also where the output was lost in the Polystore
case: the report, the note of the task (`recordLeftOut` in `cmd/hephaestus/mergequeue.go`), or the
message of the tool agent.

## Acceptance criteria

- [ ] The detail of a bookmark left out for the checks has the command line of the checks, the exit
      code or the signal, and the last lines of the output.
- [ ] Empty output gives a clear text, for example "the checks printed nothing and exited with 1".
- [ ] The full output of each run of the checks is saved below the shared directory of the repo, and
      the report and the note of the task give its path. Old logs are removed after a set time or
      count.
- [ ] With `--batch`, the detail tells which bookmarks were on the line when the checks failed.
- [ ] Tests cover empty output, long output, and the saved log.

## Out of scope

- A timeout of the checks: [[merge-queue-check-timeouts]].
- A match of a failed test to a known flaky test: [[merge-queue-known-flaky-tests]].

## Notes

## Resolution
