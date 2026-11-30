---
title: "Lint only the files of a change"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, lint]  # The components that the work touches, for example [widget-scheduler, plan]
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

# Lint only the files of a change

## Summary

`sisyphus lint` must take paths, and a revision to lint the files changed since it, so that an agent
can check its own work without the problems of the rest of the repo.

## Context

Feedback from an agent in another project (movie-night), 2026-11-30. `lint` on its `main` had 12
problems that the agent did not cause (see [[lint-unreleased-placeholder-link]]). The agent could not
tell from them whether its new issue file was valid, and it went on past a failed lint.

`lint` checks every issue and every Markdown file of the repo, and takes no arguments
(`cmd/sisyphus/lint.go`). `sisyphus links <file>` already checks the links of one file.

## Acceptance criteria

- [ ] `sisyphus lint <path>...` reports only the problems in those files. Checks that need the whole
      repo still use it: for example, a `depends-on` cycle is reported when it goes through one of
      the files.
- [ ] `sisyphus lint --changed-since <rev>` lints the Markdown files that changed since `<rev>`, in
      jj and in git, with the files of the working copy.
- [ ] The summary line tells how many files were checked, and that it was not the whole repo.
- [ ] The exit code is 1 only for a problem in the selected files.
- [ ] The MCP tool of `lint` has the same arguments.
- [ ] Tests cover paths, `--changed-since` in jj and in git, and a cycle that goes through a selected
      file.

## Out of scope

- Lint in CI: it keeps the whole repo.

## Notes

## Resolution
