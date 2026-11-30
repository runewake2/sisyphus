---
title: "Keep the repo template and the kit template in step"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, template, tests] # The components that the work touches, for example [widget-scheduler, plan]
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

# Keep the repo template and the kit template in step

## Summary

The repo has two copies of the issue template: `issues/TEMPLATE.md` and the one that `sisyphus init`
writes, `cmd/sisyphus/kit/issues/TEMPLATE.md.tmpl`. Their wording is different on purpose, but they
must have the same fields, in the same order, with the comments in the same column. A test must check
this.

## Context

Found by Claude while it fixed [[align-template-comments]], 2026-11-30. The misaligned comment of
`depends-on` was in both copies, and the fix had to edit both by hand. Nothing tells a person who
changes one copy that the other copy needs the same change.

## Acceptance criteria

- [ ] A test reads the frontmatter of both templates and fails when their fields, or the order of the
      fields, are different.
- [ ] The test fails when a comment does not start in the same column as the other comments of its
      file.
- [ ] The test does not compare the text of comments, the header comments, or the body. That wording
      may differ for this repo.
- [ ] The failure message names the field and both files.

## Out of scope

- Updating issues that already exist when the template changes.
- Several templates in one repo: [[multiple-issue-templates]].

## Notes

## Resolution
