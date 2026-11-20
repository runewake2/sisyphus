# 0034: sisyphus dashboard runs sisyphus-dash

- Status: Accepted
- Date: 2026-11-20
- Version: [[unreleased-dashboard-command]]

## Context

sisyphus-dash read only the tracker that its `-issues` flag names, with the default
`~/notes/issues`. The human asked for `sisyphus dashboard --port 8080`, which serves the dashboard
of the repo of the current directory, so that the dashboard works with any sisyphus repo.

## Decision

- `sisyphus dashboard` finds the repo root as every command does, also with `-C`.
- It runs the command `sisyphus-dash` as a child process, with `-issues <root>/issues`,
  `-addr 127.0.0.1:<port>`, and `-vault` set to the directory name of the first jj workspace or
  git worktree. It passes a stop signal to the child.
- It finds `sisyphus-dash` on `PATH`, then beside the `sisyphus` binary.
- It listens only on `127.0.0.1`, because the dashboard has no authentication.
- sisyphus-dash keeps a groups file for each tracker, because two repos can have issues with the
  same name.

## Alternatives considered

- **Serve the dashboard from the sisyphus binary.** sisyphus would require a web server, a Markdown
  renderer, and the built front end. The front end needs npm, which `go install` does not run.
- **An `--addr` flag.** A user who needs another interface runs `sisyphus-dash -addr` directly.

## Consequences

- A user installs two commands: `sisyphus`, and `sisyphus-dash` with `make install`.
- An error tells how to install `sisyphus-dash` when sisyphus cannot find it.
- Groups that a user made before this change are not in the new files. No such file existed on the
  only machine that used the dashboard.
