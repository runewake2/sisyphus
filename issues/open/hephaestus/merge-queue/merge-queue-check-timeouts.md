---
title: "Tell a timeout of the checks from a failure"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, merge-queue] # The components that the work touches, for example [widget-scheduler, plan]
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

# Tell a timeout of the checks from a failure

## Summary

The merge queue must report checks that timed out separately from checks that failed, and can try
them once more, so that a bookmark is not left out only because the machine was overloaded.

## Context

Feedback from an agent in Polystore, 2026-11-30, one of the three most costly problems there. Several
bookmarks were left out only because the machine was overloaded and the tests timed out.

The merge queue has no timeout of its own: `runChecks` runs the checks until they exit or the run
stops. A timeout comes from the tools in the checks, for example `go test -timeout`, and looks like
any other failure.

## Acceptance criteria

- [ ] A per-repo setting, and a flag, give a timeout for one run of the checks. At the timeout, the
      merge queue stops the checks with every program that they started.
- [ ] A bookmark left out for a timeout has the reason `timeout`, not `checks`.
- [ ] A setting can retry the checks once after a timeout or a failure, and the report tells that a
      retry happened and its result.
- [ ] A decision on a wait for low load before the checks run. Record it in the Notes.
- [ ] Tests cover a timeout, a retry that passes, and a retry that fails.

## Out of scope

- The output of failed checks: [[merge-queue-explain-failed-checks]].

## Notes

## Resolution
