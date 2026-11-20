---
title: "Share the issue parser and the wikilink resolver as internal packages"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: x-large        # small | medium | large | x-large
tags: [feature, issue-files, dash, hephaestus] # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/share-parser-libraries # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [share-parser-libraries] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Share the issue parser and the wikilink resolver as internal packages

## Summary

Move the rules that read the files of a tracker from package main of cmd/sisyphus to internal packages, and make the dash and hephaestus use them instead of their copies.

## Context

The parser of issue files, the Markdown structure rules, the wikilink resolver, and the check rules are unexported code in package main of cmd/sisyphus. internal/dash/tracker ports them, with yaml.v3 and copied regexes. internal/hephaestus/wikilink is a third copy of the wikilink scanner. The human decided (2026-11-20): the packages go in internal/, and hephaestus may use the parser and the wikilink packages.

## Acceptance criteria

- [x] Each sub-issue is closed. ✅ 2026-11-20

## Out of scope

- Public packages. The human chose internal/ ([[0005-shared-parser-packages-in-internal]]).

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-shared-parser-packages]], in six changes, one for each sub-issue. See [[0005-shared-parser-packages-in-internal]] and [[0006-hephaestus-uses-the-shared-file-format-packages]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
