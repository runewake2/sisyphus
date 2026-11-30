---
title: "Explain a checkout that has a .jj or .git but no files"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [bug, errors]    # The components that the work touches, for example [widget-scheduler, plan]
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

# Explain a checkout that has a .jj or .git but no files

## Summary

When sisyphus runs in a checkout that is only half made (a `.jj` or `.git`, but no files), the error
must say that, not suggest `sisyphus init`.

## Context

Feedback from an agent in Polystore, 2026-11-30. The error was `rootNotFound` in
`cmd/sisyphus/repo.go`: "Cannot find the repo root. … To set up issue tracking here, run: sisyphus
init". In a half-made checkout, `sisyphus init` would make a second tracker.

The agent also reported that the `scripts/check.sh` of Polystore fails at its last step when
`sisyphus` is not on `PATH`. That is mostly the script of Polystore. [[pin-sisyphus-version]] adds a
way to run the expected version with `go run`.

## Acceptance criteria

- [ ] When the directory, or one above it, has a `.jj` or `.git` but no `issues/TEMPLATE.md` and
      almost no files, the error tells that the checkout seems incomplete, and tells to check it out
      again (for example `jj workspace update-stale`, or `git checkout`).
- [ ] The hint to run `sisyphus init` stays for a repo that has files but no tracker.
- [ ] Tests cover both cases.

## Out of scope

- The scripts of other repos.

## Notes

## Resolution
