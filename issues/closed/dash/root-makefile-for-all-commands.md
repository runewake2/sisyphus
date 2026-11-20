---
title: "Build every command with one Makefile at the repo root"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, dash, repo] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/root-makefile # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [root-makefile] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Build every command with one Makefile at the repo root

## Summary

Replace cmd/sisyphus-dash/Makefile with a Makefile at the root that builds, installs, and tests sisyphus, sisyphus-mcp, hephaestus, and sisyphus-dash.

## Context

cmd/sisyphus-dash had its own Makefile, and the other commands had none. The human asked to move it to the root and build all three projects with it.

## Acceptance criteria

- [x] The root Makefile builds the four commands. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `make -n build | grep -c "go build -o .bin/" | grep -qx 4`
- [x] make install installs the four commands, after the front end. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `make -n install | tail -1 | grep -q "go install ./cmd/sisyphus ./cmd/sisyphus-mcp ./cmd/hephaestus ./cmd/sisyphus-dash"`
- [x] The dash has no Makefile of its own. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `test ! -f cmd/sisyphus-dash/Makefile`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- CI keeps its own steps; it does not run make.
- [[dash-front-end-for-go-install]].

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-root-makefile]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
