---
title: "Draw sub-issues in the Backlog as a tree with guides and context rows"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, dash]  # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/backlog-tree-guides # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [root-makefile] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Draw sub-issues in the Backlog as a tree with guides and context rows

## Summary

Draw the sub-issues of the Backlog view with tree guides for each level, show a hidden ancestor of a matching sub-issue as a context row, and let a parent fold its sub-issues.

## Context

The Backlog view drew every sub-issue with one elbow at any depth, so siblings and depth were hard to see. A sub-issue whose parent the filters hid became a top-level row, and with the default state filter the closed middle levels hid every deeper level. The human chose tree guides with context rows and collapse (2026-11-20).

## Acceptance criteria

- [x] The rows of a tree of three levels have a line for each level that continues. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `cd cmd/sisyphus-dash/web && node --test src/lib/tree.test.js`
- [x] The front end passes svelte-check and builds. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `cd cmd/sisyphus-dash/web && npm run check && npm run build`
- [x] In a browser, the guides join between rows, and a context row is dimmed. ✅ 2026-11-20

## Out of scope

- The Graph view, which draws the tree of one issue.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-backlog-tree-guides]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
