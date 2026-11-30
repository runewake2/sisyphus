---
title: "Select one of several issue templates in new"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: large          # small | medium | large | x-large
tags: [feature, template, new] # The components that the work touches, for example [widget-scheduler, plan]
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

# Select one of several issue templates in new

## Summary

A repo must be able to have more than one issue template, for example for a bug report, a feature
request, and a security issue, and `sisyphus new --template <name>` must make the issue from the one
that it names. sisyphus must also help a repo add and change its templates.

## Context

A human asked for this on 2026-11-30. Each kind of issue needs other sections: a bug report needs
steps to reproduce, the expected and the actual result, and the version; a security issue needs the
impact, the affected versions, and a disclosure state; a feature request needs the motivation.

Today there is one template, `issues/TEMPLATE.md`, and `new` always copies it. `init` writes it from
the kit, `cmd/sisyphus/kit/issues/TEMPLATE.md.tmpl`, and `init --force` restores it. A person can
already change the file by hand. The file has a second job: it marks the root of the tracker
(`findRoot` and `trackerAbove`), so it must stay.

Other issues depend on the sections of the template and must work with each template:

- [[lint-template-placeholders]] and [[tick-acceptance-criteria]] find template text and criteria.
- [[new-complete-issue]] adds `--summary`, `--criteria`, and other flags for named sections.
- [[template-header-points-to-new]], [[align-template-comments]], and
  [[strip-frontmatter-comments]] change the header and the frontmatter comments.

## Acceptance criteria

- [ ] A repo can keep more templates in one directory, for example `issues/templates/<name>.md`.
      `lint`, `list`, and the other commands never read a template as an issue, and the files are
      not in the link index as issues.
- [ ] `issues/TEMPLATE.md` stays the default template and the marker of the root.
- [ ] `sisyphus new --template <name>` makes the issue from that template. An unknown name fails,
      and the error lists the templates. Without `--template`, `new` uses the default.
- [ ] A template can set default frontmatter values, for example `tags: [bug]` or
      `priority: high` for a security issue. A flag of `new` wins over a default of the template.
- [ ] The issue records its template, for example in a `template:` field, so that `lint` can check
      the sections of that template.
- [ ] `sisyphus templates` lists the templates, with the description of each. A command adds a new
      template from the default, for example `sisyphus templates add bug`.
- [ ] `init` can write example templates for a bug report, a feature request, and a security issue,
      for example with `init --templates`. It does not overwrite templates that exist.
- [ ] The checks of the other issues above use the sections of the template of each issue, not only
      the sections of the default.
- [ ] The MCP tool of `new` takes the template, and an MCP tool lists the templates.
- [ ] The docs of `new`, `init`, and the issue format tell how templates work.
- [ ] Tests cover a second template, its default values, an unknown name, lint with two templates,
      and the root of the tracker with a templates directory.
- [ ] A decision record tells where the templates live, how an issue records its template, and how
      lint checks sections.

## Out of scope

- A private flow for security issues, for example a tracker that is not in the repo. A security
  issue in `issues/` is public to everyone who can read the repo. Create a separate issue if
  security reports must stay private.
- A template that changes the frontmatter fields that sisyphus needs, such as `state` and `title`.

## Notes

- Decide whether a template can leave out a section that the commands use, for example Acceptance
  criteria. The flags of [[new-complete-issue]] must then fail with a clear error for that template.
- Decide whether the kind of an issue is only its template, or also a tag. A tag is already
  searchable with `list --tags`.

## Resolution
