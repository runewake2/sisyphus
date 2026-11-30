---
title: "Match a failed test of the merge queue to a known flaky test"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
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

# Match a failed test of the merge queue to a known flaky test

## Summary

When the checks fail, the merge queue must tell whether a failed test is a known flaky test, with a
link to its issue, so that a person does not look again at a known problem.

## Context

Feedback from an agent in Polystore, 2026-11-30. It asked for a `flaky` tag with a list of test
names, a `sisyphus flaky` command, and a match in hephaestus.

sisyphus already has the parts for the data: a tag (`--tags flaky`) and `metadata` (for example
`metadata: {tests: "TestA,TestB"}`), with filters in `list`. sisyphus does not manage agents
([[0029-sisyphus-does-not-manage-agents]]), so the match belongs in hephaestus.

## Acceptance criteria

- [ ] A convention for a flaky test issue: the tag `flaky`, and the names of the tests in a metadata
      key. The agent guide of hephaestus tells it.
- [ ] When the checks fail, the merge queue finds the names of the failed tests in the output, for
      at least `go test`, and matches them to the open `flaky` issues.
- [ ] The detail of the left-out bookmark tells each match, with the issue name.
- [ ] Tests cover a match and no match.

## Out of scope

- A retry for flaky tests: [[merge-queue-check-timeouts]] has a retry.
- A `sisyphus flaky` command: `sisyphus list --tags flaky` is sufficient.

## Notes

## Resolution
