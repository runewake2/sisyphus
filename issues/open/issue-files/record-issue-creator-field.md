---
title: "Record who created an issue"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, issue-files] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-12-03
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

# Record who created an issue

## Summary

`sisyphus new` must record who created an issue in a `creator` field. The field never changes after the issue is created.

## Context

An issue file has no field that tells who created it. `owner` is the current worker, and sisyphus clears it when the issue returns to open. `approver` accepts the work. When one tool commits the issue files for many agents, the VCS history cannot tell the creators apart. A bulk import also gives one author to many issues.

The dashboard (`cmd/sisyphus-dash`) can show, filter, and group issues by creator. It reads a `creator` field when the file has one, so this change needs no dashboard change.

[[close-records-owner]] is related: it records who did the work of a closed issue. This issue records who created the issue, and that value never changes.

## Acceptance criteria

- [ ] `sisyphus new --creator <name>` writes `creator: <name>`. Without the flag, `new` uses `SISYPHUS_OWNER`, as the `owner` default does.
- [ ] The `sisyphus_new` MCP tool takes `creator`.
- [ ] `update`, `start`, `close`, `abandon`, and `rename` keep `creator` unchanged.
- [ ] `show --json` and `list --json` include `creator`.
- [ ] `issues/TEMPLATE.md`, the kit template, and [[issue-format]] describe the field.
- [ ] `sisyphus lint` accepts an issue without `creator`, because existing issues do not have one.
- [ ] The tests of the repo pass.
  check: `go test ./...`

## Out of scope

- A value for the existing issues. A repo can add the field by hand.
- Who did the work of a closed issue. [[close-records-owner]] covers that.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

<Complete this section when you close the issue.
- Completed: tell what was done. Link to the changelog version and the decision records, for example `[[0.0.5]]`.
- Abandoned: tell why the work stopped. Link to the issue or decision that replaces it, if one exists.>

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
