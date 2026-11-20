---
title: "Remove the defaults of one machine from sisyphus-dash"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: low          # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [dash]           # The components that the work touches, for example [widget-scheduler, plan]
created: 2026-11-20
closed:                # YYYY-MM-DD. Set this only when state is closed.
owner:                 # The person or agent working on the issue. Cleared when the issue returns to open.
approver:              # The person or agent who accepts the issue when it closes.
bookmark:              # samw/ai/<workspace-name> of the agent that does the work. Set this when work starts.
workspaces: []         # jj workspaces where local work on the issue has happened, for example [sisyphus-move-commands].
metadata: {}           # Optional. Arbitrary key-value notes, for example an AI agent session id to resume work with context: {session-id: "abc123"}.
deferred-from: "[[dash/move-sisyphus-dash-into-repo]]" # Optional. The issue (as a quoted wikilink) or bookmark that deferred this work.
parent:                # Optional. The parent issue (as a quoted wikilink), if this issue is a sub-issue.
depends-on: []           # Optional. Issues (as quoted wikilinks) that must close before this one can start, for example `["[[faster-startup]]"]`.
remote:                # Optional. A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo.
---

# Remove the defaults of one machine from sisyphus-dash

## Summary

Give the flags -issues and -vault of sisyphus-dash defaults that do not name the directories of one machine.

## Context

The flags -issues and -vault of cmd/sisyphus-dash default to ~/notes/issues and the vault notes. CONTRIBUTING says that sisyphus must not know about a particular repo. A default that finds the tracker as sisyphus does (the nearest issues/ directory) fits that rule.

## Acceptance criteria

- [ ] The help of `sisyphus-dash` names no directory below `notes`.
  check: `! go run ./cmd/sisyphus-dash -h 2>&1 | grep -q notes`

## Out of scope

- The location of the groups file.

## Notes

2026-11-20: `sisyphus dashboard` ([[sisyphus-dashboard-command]]) now runs the dash for the repo of the current directory. Only a direct run of `sisyphus-dash` still uses the defaults ~/notes/issues and notes.

## Resolution

<Complete this section when you close the issue.
- Completed: tell what was done. Link to the changelog version and the decision records, for example `[[0.0.5]]`.
- Abandoned: tell why the work stopped. Link to the issue or decision that replaces it, if one exists.>
