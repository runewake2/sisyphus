---
title: "Warn about template text in an issue"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: high         # critical | high | medium | low
effort: medium         # small | medium | large | x-large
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

# Warn about template text in an issue

## Summary

`sisyphus lint` and `sisyphus close` must tell when the Summary, the Context, or the Acceptance
criteria of an issue still hold the placeholder text of the template. Today an issue can be closed
with only its Resolution filled, and lint reports "no problems".

## Context

Feedback from an agent in another project (disc-ripper), 2026-11-30. 60 of its 61 closed issues,
and 201 issue files in its repo, still have the placeholders of the template, for example
`<One or two sentences. Tell what must change and why.>`. The agent ran `sisyphus new`, then
`sisyphus close -m` at once. Nothing warned it. Agents are told to read the warnings on stderr, so
a warning of `close` is the cheapest place to catch it.

The code knows the placeholders already: `isTemplateText` in `cmd/sisyphus/cli.go` finds a section
that holds only the template text, and `edit --append` replaces such a section.

This repo has the same problem: on 2026-11-30, 16 of 154 closed issues and 5 of 41 open issues have
template text. So the first step must be a warning, not a problem that fails `lint`.

## Acceptance criteria

- [ ] `sisyphus lint` warns about each in-progress or closed issue whose Summary, Context, or
      Acceptance criteria holds only template text. The warning names the issue and the sections.
- [ ] `sisyphus close` (and `update <name> closed`) warns on stderr when it closes such an issue,
      and names the sections. It still closes the issue.
- [ ] `sisyphus start` warns in the same way, because an agent starts work from the issue text.
- [ ] Open issues get no warning: an open issue can wait for its text.
- [ ] The warnings are in the `--json` output of the commands and in the MCP tools.
- [ ] Tests cover lint, close, and start, with a section that is template text and a section that
      has text below a placeholder.
- [ ] The docs of `lint` and `close` tell about the warning.
- [ ] The check also covers template text in Out of scope and Notes, as a separate, lighter warning: those sections can be empty.

## Out of scope

- A change of the warning of `lint` into a problem that fails it. Decide that after the repos that
  use sisyphus have cleaned their issues.
- A fix of the 16 closed issues of this repo. Create a separate issue for that.

## Notes

- Decide whether an issue that is closed as `abandoned` gets the warning. An abandoned issue can
  have a short body.

- 2026-11-30: a second request, from an agent in another project (voxelvr). When it closed an issue, the only warning was about the empty Resolution, while the Acceptance criteria still read `- [ ] <Condition>` and Out of scope and Notes held template text. It asked that `close` refuse such an issue unless forced, for example with `--allow-incomplete`. Decide between a warning and a refusal; a refusal breaks scripts that close at once after `new`, so it needs [[new-complete-issue]] first.

## Resolution
