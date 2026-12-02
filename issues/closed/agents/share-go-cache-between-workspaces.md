---
title: "Share the Go build and test cache between workspaces"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature]        # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-12-02
closed: 2026-12-02     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/shared-go-cache # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [shared-go-cache] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []         # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Share the Go build and test cache between workspaces

## Summary

Tell agents to run Go with -trimpath, so that the build and test cache of one workspace is used in all other workspaces. Keep one full run in the merge queue, so that the cache does not hide flaky tests.

## Context

Each agent works in its own workspace at its own path. Go puts the absolute source paths into the compiled packages and test binaries, so identical code in two workspaces gets different cache keys. A check in a new workspace compiles and tests everything again, also the packages that the change does not touch. With -trimpath, the paths are not in the binaries, and the cache hits across workspaces (tested: internal/hephaestus/watch was (cached) in a copy of the workspace at a different path with -trimpath, and ran again without it).

## Acceptance criteria

- [x] AGENTS.md tells agents to run each go command with GOFLAGS=-trimpath, and not to clear the Go cache or disable it with -count=1 in ordinary checks.
- [x] docs/agent-guide.md tells other repos why separate workspaces break path-dependent build caches, and how to fix it for Go.
- [x] The repo-check role runs go vet with -trimpath.
- [x] The merge-queue role runs go vet with -trimpath, and go test with -trimpath and -count=1, so that it runs every test one time.
- [x] An unreleased changelog entry.

## Out of scope

- Set GOFLAGS for the whole machine (go env -w GOFLAGS=-trimpath, or the sandbox environment file). A human decides this.
- A GOCACHE on a larger volume, and a schedule to trim the cache. Go removes cache entries that were not used for 5 days.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Agents run Go with GOFLAGS=-trimpath (AGENTS.md rule 6). The agent guide has a section on build caches. repo-check and merge-queue use -trimpath; the merge queue runs the tests with -count=1. See [[unreleased-shared-go-cache]].

