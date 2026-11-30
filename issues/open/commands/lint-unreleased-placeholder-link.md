---
title: "Make lint clear about a link to a version that is not given yet"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [feature, lint]  # The components that the work touches, for example [widget-scheduler, plan]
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

# Make lint clear about a link to a version that is not given yet

## Summary

A decision record of movie-night says `- Version: [[unreleased]]`, and `lint` reports each one as a
missing link: 12 problems on a clean `main`. Lint must tell how to fix such a link, so that a failed
lint on `main` means something again.

## Context

Feedback from an agent in another project (movie-night), 2026-11-30. Its records 0020 to 0031 have
`- Version: [[unreleased]]`, and `lint` exits 1 on `main`. The agent proposed placeholder link
targets in the config, or a separate kind of problem that does not fail lint.

The convention of this repo is a link to the unreleased entry: `[[unreleased-<topic>]]`
([[CONTRIBUTING#Decisions]]). The merge queue renames the entry to its version and changes each link
to it, so the record reads `[[0.0.73]]` after the merge. The agent saw this work in the Resolution of
an issue. A bare `[[unreleased]]` names no entry, so the merge queue cannot give it a version, and
the link stays missing for ever. So the records are probably not a fault of hephaestus: they have a
link that no tool can resolve. Nobody checked the movie-night repo; confirm this from its history
before the work starts.

## Acceptance criteria

- [ ] `lint` reports a link to `[[unreleased]]` with a hint: link to the unreleased entry of the
      change, `[[unreleased-<topic>]]`, which the merge queue changes to the version.
- [ ] The docs of `lint` and the decision record part of the template docs tell the convention.
- [ ] A decision record tells whether projects can declare placeholder link targets, and why.
- [ ] Tests cover the hint.

## Out of scope

- A check in hephaestus that refuses a new decision record whose `Version:` does not link to an
  entry of the same change. Create a separate issue if lint is not sufficient.
- A fix of the records of movie-night. Its owner fixes them.

## Notes

## Resolution
