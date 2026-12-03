---
title: "Leave the template field comments out of new issues"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, issue-files] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-12-03
closed: 2026-12-03     # YYYY-MM-DD. Set this only when state is closed.
owner: corp-3c/new-omits-template-comments # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/new-omits-template-comments # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [new-omits-template-comments] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {session-id: "c6228505-7982-4852-b893-9f60823a5d5b"} # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []         # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Leave the template field comments out of new issues

## Summary

Make `sisyphus new` leave out the inline comment of each frontmatter field of the template. An existing issue keeps its comments, and a command that changes it keeps them.

## Context

The issue template has a comment after the value of each field, for example `owner:  # The person or agent working on the issue. Cleared when the issue returns to open.` `sisyphus new` drops the `#` lines at the top of the frontmatter, but it keeps these inline comments. So each issue repeats the documentation of every field.

- The comments make each read of an issue longer: `show`, each diff, and each read by an agent.
- A change to a comment in the template changes only the new issues, so old and new issues disagree. [[align-template-comments]] had to change the comment column, and the existing issues kept the old column.
- [[issue-format]] and the template itself already describe every field.

[[strip-frontmatter-comments]] asks for a decision on where the comments stay, and for a way to remove them from existing issues. This issue makes the decision and changes `new`. The removal from existing issues stays in [[strip-frontmatter-comments]].

Related: [[keep-templates-in-step]] and [[template-header-points-to-new]] change the same template files. [[multiple-issue-templates]] adds more templates, and each one must get the same behavior.

## Acceptance criteria

- [x] A new issue has no inline comment on a frontmatter line. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestNewLeavesTheFieldCommentsOutOfTheIssue ./cmd/sisyphus/`
- [x] An update of an issue that has inline comments keeps them in their column. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test -count=1 -run TestUpdateKeepsInlineCommentsAndTheBody ./cmd/sisyphus/`
- [x] [[sisyphus-new]] and [[issue-format]] describe the behavior, and a decision record gives the reason. ✅ 2026-12-03
- [x] The tests of the repo pass. [last-run:: 2026-12-03] ✅ 2026-12-03
  check: `go test ./...`

## Out of scope

- A rewrite of the existing issue files. A repo can remove the comments by hand.
- A template option that keeps the comments in new issues. Add one when a repo asks for it.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Done in [[unreleased-new-omits-template-comments]]. `sisyphus new` removes the comment after the value of each frontmatter field of the template. An existing issue keeps its comments, and a command that changes a field keeps the comment in its column. [[0035-new-issues-omit-field-comments]] records the decision. The removal of the comments from existing issues stays in [[strip-frontmatter-comments]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
