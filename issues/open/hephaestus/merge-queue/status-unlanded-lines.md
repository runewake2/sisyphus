---
title: "Show the merge-queue lines that are not in main"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, status, merge-queue] # The components that the work touches, for example [widget-scheduler, plan]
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

# Show the merge-queue lines that are not in main

## Summary

`hephaestus status` must list the merge-queue lines that are not in `main`, in order, with their
issues and versions, and confirm that each version commit changed only the version files. A person
uses it to move `main`.

## Context

Feedback from an agent in Polystore, 2026-11-30. `main` there is 190 commits behind the merge
queue. `hephaestus status` shows only the last line of the merge queue, with the recommendation of
the release manager.

The check of version commits is the one of [[version-commit-carries-unrelated-tree]]: a version commit
must change only the files that the version step wrote. For a commit that is already made, the check
is that it changes only `VERSION`, `CHANGELOG.md`, `changelog/`, renamed decision records, and links.

## Acceptance criteria

- [ ] `hephaestus status` (or a subcommand) lists each `merge-queue/*` line that `main` does not
      contain, oldest first, with its bookmarks, their issues, and the versions that it gave.
- [ ] For each version commit, it tells whether the commit changed only version files, and lists the
      other paths if not.
- [ ] It tells the command that moves `main` to each line.
- [ ] `--json` has the same data.
- [ ] Tests cover two lines, and a version commit with another path.

## Out of scope

- A move of `main` by hephaestus.

## Notes

## Resolution
