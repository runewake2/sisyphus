---
title: "Check the sisyphus-dash front end in CI"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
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

# Check the sisyphus-dash front end in CI

## Summary

Add a CI job that runs the checks and the build of the dash front end, so that a change to the front end cannot break it without a failure.

## Context

CI runs only the Go checks. The front end in cmd/sisyphus-dash/web has svelte-check and node tests (npm run check), and a vite build. A CI job needs actions/setup-node pinned to a commit SHA, as the other actions in .github/workflows/ci.yml are.

## Acceptance criteria

- [ ] `.github/workflows/ci.yml` runs `npm ci`, `npm run check`, and `npm run build` in `cmd/sisyphus-dash/web`.
  check: `grep -q "npm run check" .github/workflows/ci.yml`
- [ ] Each new action is pinned to a commit SHA.

## Out of scope

- The Go checks of the dash. The Go job already runs them.

## Notes

<Record progress, findings, and open questions here while the work continues.>

## Resolution

<Complete this section when you close the issue.
- Completed: tell what was done. Link to the changelog version and the decision records, for example `[[0.0.5]]`.
- Abandoned: tell why the work stopped. Link to the issue or decision that replaces it, if one exists.>
