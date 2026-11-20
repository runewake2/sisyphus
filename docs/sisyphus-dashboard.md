# sisyphus dashboard

Serve a web dashboard of the issues of the repo, on your own computer.

## Usage

```bash
sisyphus dashboard [--port <port>]
```

## Flags

| Flag | Meaning |
|---|---|
| `--port` | The port on `127.0.0.1` to serve the dashboard on. Default: `8484`. |

## Behavior

- sisyphus finds the repo root as every command does (see [[commands#How sisyphus finds the repo]]),
  so `-C <directory>` serves another repo.
- The dashboard is the separate command `sisyphus-dash`. sisyphus runs it with the `issues/`
  directory of the repo, and stops it when you press Ctrl-C.
- sisyphus looks for `sisyphus-dash` on `PATH`, then in the directory of the `sisyphus` binary.
  Install it with `make install` in `cmd/sisyphus-dash` of the sisyphus repo: `go install` alone
  makes a binary without the front end.
- The dashboard listens only on `127.0.0.1`, because it has no authentication.
- The dashboard reads the issue files and never writes them. It shows a change within a few
  seconds. The only file that it writes is a groups file for the repo, below
  `~/.config/sisyphus-dash/groups/`.
- A wikilink to a document that is not an issue opens in Obsidian, in the vault with the name of the
  directory of the first jj workspace or git worktree of the repo.

## Output

The log of `sisyphus-dash` on stderr: first the number of issues and the address of the dashboard.
When `sisyphus-dash` is not installed, or the port is not from 1 to 65535, an error and exit
code 1. When `sisyphus-dash` fails, for example because another program uses the port, its own
message, then `Error: sisyphus-dash: exit status 1`.

## Examples

```bash
sisyphus dashboard                         # http://127.0.0.1:8484
sisyphus dashboard --port 8080
sisyphus -C ../other-repo dashboard
```
