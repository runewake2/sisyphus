---
title: "Keep one list when edit appends a list item"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [bug, edit]      # The components that the work touches, for example [widget-scheduler, plan]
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

# Keep one list when edit appends a list item

## Summary

`sisyphus edit <name> <section> --append` puts a blank line before the new text. When the section
is a list and the text is a list item, the list splits in two. The append must keep one list.

## Context

Found by Claude while it used sisyphus in this repo, 2026-11-30. An append of `- [ ] two` to an
Acceptance criteria section with `- [ ] one` gives:

```
- [ ] one

- [ ] two
```

Markdown renders two lists, and a count of criteria that reads list blocks can miss the second one.
The blank line comes from `appendToSection` in `cmd/sisyphus/issues.go` ("after a blank line"). It
is correct for a paragraph.

## Acceptance criteria

- [ ] When the last line of the section is a list item and the appended text starts with a list
      item, the append adds no blank line.
- [ ] A paragraph after a paragraph still gets a blank line.
- [ ] Tests cover a list item after a list, a paragraph after a list, and a list item after a
      paragraph.

## Out of scope

- A command to add or tick criteria: [[tick-acceptance-criteria]].

## Notes

## Resolution
