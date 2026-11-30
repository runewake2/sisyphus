---
title: "Let a repo pin the sisyphus version that it expects"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, init]  # The components that the work touches, for example [widget-scheduler, plan]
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

# Let a repo pin the sisyphus version that it expects

## Summary

A repo must be able to say which version of sisyphus it expects, so that an agent can install or run
that version, and so that `sisyphus` can warn when it is older or newer.

## Context

Feedback from an agent in another project (polyconnect), 2026-11-30. sisyphus was not installed in
its sandbox, and nothing told it which version the repo uses. The agent proposed `go run
github.com/runewake2/sisyphus/cmd/sisyphus@<version> lint`, which needs a version to put there.

`sisyphus init` writes only `issues/` ([[sisyphus-init]]). `sisyphus-mcp` already compares its version
with the version of `sisyphus`. The header of the template is [[template-header-points-to-new]].

## Acceptance criteria

- [ ] A repo can record the version that it expects, in one place that `init` writes, for example a
      `sisyphus-version:` line in the header of `issues/TEMPLATE.md`, or a small config file.
- [ ] Each command warns on stderr once when its version is older than the recorded one, and tells
      the `go install` command for the recorded version.
- [ ] The docs tell how to run the recorded version without an install, with `go run`.
- [ ] A decision record tells where the version is recorded, and why.
- [ ] Tests cover an older, the same, and a newer version, and a repo with no recorded version.

## Out of scope

- An install of sisyphus by sisyphus itself.

## Notes

- 2026-11-30: an agent in another project (voxelvr) could not find the binary on `PATH`, because `go install` puts it in `$(go env GOPATH)/bin`. It proposed that the docs tell how to add that directory to `PATH`, or that sisyphus ships release binaries. Decide on release binaries in a separate issue.

## Resolution
