---
title: "Record the bookmark that work is based on"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, start, status, lint] # The components that the work touches, for example [widget-scheduler, plan]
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

# Record the bookmark that work is based on

## Summary

When work on an issue starts on a bookmark that has not merged, sisyphus must record that base, and
tell when the base has not landed. Today only the commit message can say so.

## Context

Found by Claude while it used sisyphus in this repo, 2026-11-30. The issue
`align-template-comments` existed only on `samw/ai/feedback-issues`, which had not merged. The work
on it had to start on that bookmark, so `samw/ai/align-template` was based on
`samw/ai/feedback-issues`. Only the commit body recorded this. `sisyphus start` has no option for it,
and the frontmatter has no field for it. A reviewer, the human who merges, and the merge queue cannot
see that one bookmark must merge before the other, or with it.

## Acceptance criteria

- [ ] `sisyphus start` accepts `--base <bookmark>`. It records the base in the issue, for example in
      a `base:` field next to `bookmark:`.
- [ ] `show` and `show --json` give the base.
- [ ] `lint` or `status` warns while an issue is in progress and its base has not landed on `main`.
      The warning names the base bookmark.
- [ ] Without `--base`, the behavior does not change.
- [ ] Tests cover jj and git.

## Out of scope

- Rebasing the bookmark when its base changes. jj and git do that.
- Links to issues that exist only on another bookmark: `link-to-other-workspace-issue`.

## Notes

## Resolution
