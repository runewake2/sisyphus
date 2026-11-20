---
title: "Make hephaestus use internal/wikilink"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [hephaestus]     # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/share-parser-libraries # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [share-parser-libraries] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent: "[[issue-files/share-parser-libraries]]" # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: ["[[issue-files/wikilink-package]]"] # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Make hephaestus use internal/wikilink

## Summary

Make hephaestus use internal/wikilink instead of its copy, and allow hephaestus the file format packages in the boundary test.

## Context

internal/hephaestus/wikilink is a copy of the wikilink scanner. The human allowed hephaestus to use the shared parser and wikilink packages (2026-11-20). The boundary test TestHephaestusAndSisyphusShareNoCode and decision repo/0003 must change.

## Acceptance criteria

- [x] hephaestus has no copy of the wikilink scanner. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `test ! -d internal/hephaestus/wikilink`
- [x] wikilink.Rename follows the rules of code blocks of CommonMark. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestRenameChangesEachLinkToAnOldNameOutsideCode ./internal/wikilink`
- [x] The boundary test allows only the file format packages, and checks the dash. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run TestHephaestusAndSisyphusShareOnlyTheFileFormatPackages ./cmd/hephaestus`
- [x] The subagents match their role files. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go run ./cmd/hephaestus agent export claude --check`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- Other packages of sisyphus for hephaestus. [[0006-hephaestus-uses-the-shared-file-format-packages]] allows only the file format packages.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

Completed in [[unreleased-shared-parser-packages]]. See [[0006-hephaestus-uses-the-shared-file-format-packages]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
