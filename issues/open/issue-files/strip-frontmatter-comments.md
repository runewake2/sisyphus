---
title: "Remove the template comments from the frontmatter of a closed issue"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, template] # The components that the work touches, for example [widget-scheduler, plan]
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

# Remove the template comments from the frontmatter of a closed issue

## Summary

The frontmatter of each issue keeps the comments of the template, for example
`# open | in-progress | closed. Must match the directory of the file.`, also when the issue is
closed. Remove them when the issue closes, or do not write them.

## Context

Feedback from an agent in another project (voxelvr), 2026-11-30. The comments repeat in every closed
issue, and are noise there.

The comments come from the frontmatter of the template, which `new` copies. They help a person who
writes the file by hand. See also [[align-template-comments]].

## Acceptance criteria

- [ ] A decision on where the comments stay: only in `TEMPLATE.md`, in open issues, or until the
      issue closes. Record it in the Notes.
- [ ] `close` and `abandon` (or `new`, as decided) write the frontmatter without the comments, and
      keep every value and the order of the fields.
- [ ] A command or a lint option removes the comments from issues that already have them.
- [ ] Tests cover a close, and an issue whose comment holds a value that looks like a comment.

## Out of scope

## Notes

2026-12-03: [[0035-new-issues-omit-field-comments]] decides that the comments stay only in `TEMPLATE.md`. [[new-omits-template-comments]] changes `new`, so a new issue has no comments, and `close` and `abandon` need no change. The work that remains: a command or a lint option that removes the comments from the issues that already have them.

## Resolution
