---
title: "Make the dash use the shared parser packages"
state: closed          # open | in-progress | closed. Must match the directory of the file.
resolution: completed  # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: large          # small | medium | large | x-large
tags: [dash]           # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed: 2026-11-20     # YYYY-MM-DD. Set this only when state is closed.
owner: sisyphus-d5     # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark: samw/ai/share-parser-libraries # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: [share-parser-libraries] # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from:         # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent: "[[issue-files/share-parser-libraries]]" # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: ["[[issue-files/wikilink-package]]", "[[issue-files/checks-package]]", "[[issue-files/issues-index-package]]"] # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Make the dash use the shared parser packages

## Summary

Make internal/dash/tracker read issues with internal/issues, internal/issuefile, internal/wikilink, and internal/checks, and remove its port of their rules.

## Context

internal/dash/tracker ports the parser, the check rules, and the link rules. It must use the internal packages instead, and remove the port.

## Acceptance criteria

- [x] The dash has no copy of the frontmatter parser, the check rules, or the link rules. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `! grep -rqE "yaml\.Unmarshal|func parseCriteria|func parseScripts|func linkTarget|type fence struct" internal/dash`
- [x] The dash finds issues and reports their problems as sisyphus does. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test -count=1 -run "TestResolveFindsAnIssueAsSisyphusDoes|TestLoadReportsTheFrontmatterProblemsOfSisyphusLint|TestReadChecksGivesFileLinesStatusesAndProblems" ./internal/dash/tracker`
- [x] The module does not require yaml.v3. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `! grep -q "gopkg.in/yaml.v3" go.mod`
- [x] The front end passes svelte-check and builds. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `cd cmd/sisyphus-dash/web && npm run check && npm run build`
- [x] All tests pass. [last-run:: 2026-11-20] ✅ 2026-11-20
  check: `go test ./...`

## Out of scope

- The claims filter of --ready in the dash. The issue `sisyphus-dash/show-claims-in-ready-state` of the tracker in ~/notes has it.

## Notes

2026-11-20: The JSON of /api/tracker and /api/issue of the dash before and after the change is the same for copies of two trackers (270 and 211 issues), with one exception: an issue whose metadata map is on more than one line. sisyphus reads only the first line and warns; the dash now shows the same value and the same problem.

## Resolution

Completed in [[unreleased-shared-parser-packages]]. See [[0005-shared-parser-packages-in-internal]].

## Checks

<Scripts for the acceptance criteria that need more than one line. A criterion names a script with `check: [[#<script-name>]]`.
Give each script a heading "### <script-name>" in kebab-case, and one fenced code block below it, with the language sh, bash, nu, or python.>
