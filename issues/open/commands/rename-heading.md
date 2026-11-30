---
title: "Keep heading links working when a heading changes"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: medium         # small | medium | large | x-large
tags: [feature, links, rename] # The components that the work touches, for example [widget-scheduler, plan]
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

# Keep heading links working when a heading changes

## Summary

Add a command that renames a heading of a Markdown file and changes every link to it, and make
`lint` suggest the nearest heading for a link to a heading that does not exist.

## Context

Feedback from an agent in another project (polyconnect), 2026-11-30. Its docs and issues have 308
links to headings, some to numbered ones such as `[[phase-4a#8. Events]]`. `sisyphus rename` changes
the links to an issue, but not the links to a heading. A renamed or renumbered section breaks them,
and `lint` reports `missing-heading` but does not help to fix it.

`rename` and its update of links are [[sisyphus-rename]] and [[0027-rename-changes-every-link]].
`sisyphus` already suggests a name for an unknown issue ("Did you mean …?").

## Acceptance criteria

- [ ] A command, for example `sisyphus rename-heading <file> "<old>" "<new>"`, changes the heading and
      every link to it in the repo, also links with an alias, and prints the count of links.
- [ ] It fails if the old heading does not exist, or if the new heading exists already in the file.
- [ ] `lint` and `links` add to a `missing-heading` problem the nearest heading of the file, if one
      is near, for example `Did you mean [[phase-4a#8. Event log]]?`.
- [ ] The MCP tools have the same command.
- [ ] Tests cover a rename with links from several files, an alias, a heading that does not exist,
      and the suggestion.

## Out of scope

- A link to a heading in another repo ([[cross-repo-issue-links]]).

## Notes

## Resolution
