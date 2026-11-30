---
title: "Point the template header to sisyphus new"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [docs, template] # The components that the work touches, for example [widget-scheduler, plan]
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

# Point the template header to sisyphus new

## Summary

The header of the issue template says "Copy this file to issues/open/<issue-name>.md to create an
issue." Agents do that, and skip `sisyphus new` and `sisyphus slug`. The header must tell to use
`sisyphus new`.

## Context

Feedback from an agent in another project (movie-night), 2026-11-30. It wrote its issue by hand from
`TEMPLATE.md`, because it did not know that `sisyphus new` exists. A hand-made issue skips the checks
of `new`: a unique name, valid fields, and the links of `parent` and `depends-on`.

The header is in `issues/TEMPLATE.md` and in the kit of `sisyphus init`,
`cmd/sisyphus/kit/issues/TEMPLATE.md.tmpl`. See also [[align-template-comments]], which changes the
same files.

## Acceptance criteria

- [ ] The first header line of both files tells to create an issue with
      `sisyphus new <name> --title "…"`, and names `sisyphus slug` for a name.
- [ ] The header still tells the rules of the issue name for a person who writes the file by hand.
- [ ] The tests of `init` and the kit pass.
- [ ] The header names sisyphus as the tool of the tracker, with its install command (`go install github.com/runewake2/sisyphus/cmd/sisyphus@latest`), and a way to run it without an install: `go run github.com/runewake2/sisyphus/cmd/sisyphus@<version> lint`.
- [ ] The header tells to run `sisyphus lint` before a change is complete.

## Out of scope

- The docs of other projects.

## Notes

- 2026-11-30: a second request, from an agent in another project (polyconnect). sisyphus was not installed in its sandbox, so it edited the issue files by hand and wrote its own link checker, which repeats `sisyphus lint` and `sisyphus links`. Nothing in `TEMPLATE.md` told it that the tool exists. A pinned version is [[pin-sisyphus-version]].

## Resolution
