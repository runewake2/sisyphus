---
title: "Close an issue as superseded by another"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, close] # The components that the work touches, for example [widget-scheduler, plan]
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

# Close an issue as superseded by another

## Summary

Add the resolution `superseded`, with a field `superseded-by` that links to the issue that replaces
it and that lint checks, as it checks `depends-on`.

## Context

Feedback from an agent in another project (voxelvr), 2026-11-30. The user rejected a sky panorama in
favour of a ray-marched volume, so the honest resolution was "superseded by
ray-marched-belt-volume-sky-shader". The agent had to write that as prose in an abandoned issue.

The resolutions are `completed` and `abandoned` ([[issue-format]]). The template tells an abandoned
issue to link to the issue that replaces it, but only in the text of the Resolution.

## Acceptance criteria

- [ ] `resolution: superseded` is valid, and needs `superseded-by: "[[<issue>]]"`.
- [ ] `lint` checks that `superseded-by` names an existing issue that is not the issue itself, and
      that a superseded issue has the field.
- [ ] A command closes an issue as superseded, for example
      `sisyphus abandon <name> --superseded-by <issue>`, and fills the field.
- [ ] `show`, `list`, `graph`, and `--json` show the relation. `rename` changes the link.
- [ ] The MCP tools have the same argument.
- [ ] A decision record tells why this is a resolution and not only a field.
- [ ] Tests cover lint, the command, and rename.

## Out of scope

## Notes

## Resolution
