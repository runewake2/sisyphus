---
title: "Make the setup of sisyphus-mcp hard to get wrong"
state: open            # open | in-progress | closed. Must match the directory of the file.
resolution:            # completed | abandoned. Set this only when state is closed.
priority: medium       # critical | high | medium | low
effort: small          # small | medium | large | x-large
tags: [docs, mcp]      # The components that the work touches, for example [widget-scheduler, plan]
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

# Make the setup of sisyphus-mcp hard to get wrong

## Summary

The first setup of `sisyphus-mcp` failed in another project, because the client that starts MCP
servers does not search the `PATH` of the shell. The setup line of the docs must give the full path,
and sisyphus can give a way that needs only one binary.

## Context

Feedback from an agent in another project (disc-ripper), 2026-11-30. The MCP server did not start:
`Executable not found in $PATH: sisyphus-mcp`. The binary was in `~/go/bin`. The CLAUDE.md of that
project installed only `cmd/sisyphus`.

[[sisyphus-mcp]] already tells how to install `sisyphus-mcp` and has a full path in the example for
other clients, and its troubleshooting table says "Give its full path as the `command`". But its
first setup line, `claude mcp add --scope project sisyphus -- sisyphus-mcp`, has no path. An agent
copies that first line.

## Acceptance criteria

- [ ] The setup line in [[sisyphus-mcp]] and in the README writes the full path, for example
      `claude mcp add --scope project sisyphus -- "$(command -v sisyphus-mcp)"`. The text tells why.
- [ ] The troubleshooting table has the exact error `Executable not found in $PATH`.
- [ ] A decision on a `sisyphus mcp` subcommand, which runs the MCP server from the `sisyphus`
      binary, so that one `go install` covers both. Record it as a decision record. If accepted,
      implement it and keep `sisyphus-mcp` working.

## Out of scope

- The CLAUDE.md of other projects. `sisyphus init` does not write one.

## Notes

- A `.mcp.json` with a full path in a repo that several people use has the path of one machine.
  The docs must say so.

## Resolution
