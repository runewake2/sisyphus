---
title: "A scheduled role that keeps the Go build cache below a size limit"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, hephaestus] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-12-02
closed: 2026-12-02     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/shared-go-cache # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [shared-go-cache] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from: "[[agents/share-go-cache-between-workspaces]]" # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []         # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# A scheduled role that keeps the Go build cache below a size limit

## Summary

Add a tool role, go-cache-trim, that a schedule or a request starts. It removes the Go build cache entries that were not used for the longest time, until the cache is below a size limit.

## Context

Agents in many workspaces filled the Go build cache to 4.9 GB on a 20 GB root, and the disk reached 98%. Go keeps each cache entry for 5 days after its last use and has no size limit. go clean -cache frees the disk but removes all cached test results, so the next checks of all agents run in full.

## Acceptance criteria

- [x] hephaestus/roles/go-cache-trim/role.md is a tool role with trigger [request, schedule], and hephaestus roles reports no problem.
- [x] trim.sh removes the entries by age, from 72 hours down to 2 hours, until the entries are below GO_CACHE_TRIM_MAX_MB (2048 by default).
- [x] It removes only files in the entry directories 00 to ff: the fuzz corpus, README, and trim.txt stay.
- [x] It exits 1 when the entries of the last 2 hours are above the limit, and 0 when there is no cache.
- [x] The role table of agent-delegation has the role.

## Out of scope

- The scheduler daemon of hephaestus, which starts schedule roles. Until it exists, a cron job or a human sends the task, or runs trim.sh.
- Scratch folders and workspaces that agents leave behind, and the module cache.

## Notes

2026-12-02: tested trim.sh on a fake cache with entries 100, 30, 5, and 0 hours old and a fuzz corpus. A limit of 25 MiB removed the 100- and 30-hour entries and exited 0. A limit of 5 MiB removed down to the entry of the last hour and exited 1. The fuzz corpus stayed. GOCACHE=off exits 0.

## Resolution

Added the tool role go-cache-trim (hephaestus/roles/go-cache-trim/). See [[unreleased-go-cache-trim-role]].

