---
title: "Align the comments of the template frontmatter"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [bug, template]  # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-30
closed: 2026-11-30     # YYYY-MM-DD. Set this only when state is closed.
owner: claude          # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/align-template # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [align-template] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Align the comments of the template frontmatter

## Summary

In the issue template, the comment of the `depends-on: []` line starts two columns after the
comments of the other lines. Align it.

## Context

Feedback from an agent in another project (disc-ripper), 2026-11-30. The line is in
`issues/TEMPLATE.md` and in the kit of `sisyphus init`, `cmd/sisyphus/kit/issues/TEMPLATE.md.tmpl`.
Each new issue copies it.

## Acceptance criteria

- [x] The comment of `depends-on` starts in the same column as the other comments, in both files.
- [x] A test of the kit, or of `init`, still passes, and the two files stay the same.

## Out of scope

- The issues that already have the old line.

## Notes

## Resolution

Completed. The comment of `depends-on` in `issues/TEMPLATE.md` and in the kit of `sisyphus init` now starts in the same column as the other comments. The change is only whitespace in the template, so it has no changelog entry and no version. Issues that already have the old line keep it.

