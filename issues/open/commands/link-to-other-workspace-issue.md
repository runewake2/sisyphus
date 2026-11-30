---
title: "Tell when a missing link names an issue of another workspace"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, links, lint] # The components that the work touches, for example [widget-scheduler, plan]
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

# Tell when a missing link names an issue of another workspace

## Summary

When a link names an issue that is not in this checkout but is in another jj workspace or git
worktree of the repo (on a bookmark that has not merged), `lint` and `links` must tell where it is,
not only `missing`.

## Context

Found by Claude while it used sisyphus in this repo, 2026-11-30. In a new workspace on `main`, an
issue linked to `[[version-commit-carries-unrelated-tree]]`, which was on another bookmark that had
not merged. `lint` reported the link as `missing`, and the link had to go into backticks. Several
agents work in one repo at the same time ([[AGENTS]]), so this is common.

`sisyphus claims` already reads the issues of every workspace of the repo.

## Acceptance criteria

- [ ] For a missing link, `lint` and `links` look for the name in the other workspaces and worktrees
      of the repo. A match gives a status such as `in-other-workspace`, with the workspace and the
      bookmark, and the text tells that the link resolves when that bookmark merges.
- [ ] A decision on whether this status fails `lint`. Record it in the Notes.
- [ ] Workspaces of other repos are not read.
- [ ] Tests cover jj and git.

## Out of scope

- Links to other repos: [[cross-repo-issue-links]].

## Notes

## Resolution
