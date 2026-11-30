---
title: "Link to the issues of other repos"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: large          # small | medium | large | x-large
tags: [feature, wikilinks] # The components that the work touches, for example [widget-scheduler, plan]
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

# Link to the issues of other repos

## Summary

Add a wikilink form that refers to an issue of another repo, for example
`[[@github.com/<user>/<repo>/<issue-name>]]`. The link is read-only: sisyphus reads the issue of the
other repo, and never changes it.

## Context

A human proposed this on 2026-11-30. Repos that use sisyphus refer to each other's work. An example:
a Polystore issue (`merge-queue-reverted-lan-fast-path`) reported the hephaestus bug
`version-commit-carries-unrelated-tree`, and neither tracker can link to the other today.

Today a wikilink names a Markdown file of the same repo ([[CONTRIBUTING#Links between documents]]).
`sisyphus links` and `sisyphus lint` report a link to another repo as `missing`. The file name of an
issue is stable for this reason: other repos refer to it, and a rename cannot change them
([[0027-rename-changes-every-link]]).

The proposed form starts with `@`, then the host, the owner, and the repo of a git repo, then the
issue name: `[[@github.com/runewake2/polystore/merge-queue-reverted-lan-fast-path]]`. A section and an
alias work as for a local link: `[[@github.com/u/r/name#Notes|the notes]]`.

## Acceptance criteria

- [ ] The link form is in [[CONTRIBUTING#Links between documents]] and in the docs of `sisyphus links`.
- [ ] `sisyphus links` and `sisyphus lint` give an external link its own status, for example
      `external`, and do not report it as `missing`. A malformed external link is an error.
- [ ] `sisyphus rename` does not change external links.
- [ ] `sisyphus show --json` and the MCP tools return the external links of an issue as data: host,
      owner, repo, issue name, section.
- [ ] A command can resolve an external link to the issue of the other repo, read-only, for example
      `sisyphus resolve "[[@github.com/u/r/name]]"`, and shows its title and state.
- [ ] Tests cover the parse of the link, the status in `links` and `lint`, `rename`, and `resolve`.
- [ ] A decision record tells which questions of the Notes were decided, and how.

## Out of scope

- Changes to an issue of another repo. The links are read-only.
- External links in `parent` and `depends-on`, and readiness that waits for an issue of another
  repo. Create a separate issue when the read-only link works.
- `#@github.com/...` references in change descriptions and code comments.

## Notes

Open questions, to decide before the work starts:

- **Where the issue name starts.** On GitHub, a repo is always `<owner>/<repo>`, so the rest is the
  issue name, also with directories (`hephaestus/core/<name>`). On hosts with nested groups, for
  example GitLab, the path of the repo has no fixed length. A separator would remove the ambiguity,
  for example `[[@gitlab.com/group/sub/repo:name]]`. Decide whether the form is per host or has a
  separator.
- **How sisyphus reads the other repo.** Options: a local checkout from a config map
  (`github.com/u/r` → a directory), a cache of `git fetch` below the shared directory, or the API of
  the host. The network may be closed (a sandbox firewall), so a local map is the safest first step.
  Decide which revision counts: the default branch, normally `main`.
- **Obsidian.** Obsidian reads `[[@github.com/u/r/name]]` as a link to a note that does not exist,
  and a click makes an empty file `@github.com/u/r/name.md` in the vault. Decide whether that is
  acceptable, or whether the form must be a Markdown link with a scheme that sisyphus recognizes.
- **Stale links.** The other repo can close, move, or rename the issue. Decide whether `lint`
  checks external links (slow, needs the other repo) or only with a flag, for example
  `lint --external`.

- 2026-11-30: a second request, from an agent in another project (disc-ripper). The homelab repo tracked its half of the metrics work as `scrape-disc-ripper-metrics`, and the disc-ripper issues could not link to it. `remote` takes only a URL. It proposed repo aliases in config and the form `[[homelab:scrape-disc-ripper-metrics]]`, and asked that `sisyphus graph` show work that is split between repos. An alias also answers the question of where the issue name starts, and keeps the links short. Decide between the host form and the alias form, or permit both.

## Resolution
