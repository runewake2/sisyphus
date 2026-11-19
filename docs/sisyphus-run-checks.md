# sisyphus run-checks

Run the check command of each acceptance criterion of an issue, and set each checkbox to the
result. A criterion that a script can verify then costs an agent no tokens.

## Usage

```bash
sisyphus run-checks <name> [--list | --dry-run] [--dir <directory>] [--timeout <duration>] [--json]
```

`<name>` is an issue's full name, its file name, `[[issue-name]]`, `#issue-name`, or a path to the
issue.

## Flags

| Flag | Meaning |
|---|---|
| `--list` | Print the checks, and run nothing. |
| `--dry-run` | Run the checks, and change no checkbox. |
| `--dir` | The directory to run the checks in, relative to the working directory. |
| `--timeout` | The time limit of one check, as a Go duration such as `10m`. The default is `5m`. |
| `--json` | Print the result as JSON. |

## Behavior

A check is a line `check: ` with one command in backticks, indented below a checkbox item of the
Acceptance criteria section (see [[issue-format#Checks]]):

```markdown
- [ ] The tests pass.
  check: `go test ./...`
- [ ] A user can log in once after a password reset.
```

`run-checks` runs the checks in the order of the file, one at a time. It runs each command with
`sh -c`, with no standard input. Exit code 0 is a pass. After the last check, it sets the checkbox
of each criterion to its result: `[x]` for a pass, and `[ ]` for a failure or a timeout. So a
check that passed before and fails now clears its checkbox. A criterion without a check does not
change. When no checkbox changes, the file is not written.

- **Directory**: `--dir`, else the `check-dir` key of the issue's `metadata`, relative to the repo
  root (a value that starts with `~/` is relative to the home directory), else the repo root. In a
  repo whose issues and code are in different places, set `check-dir` or give `--dir`.
- **Time limit**: a check that runs longer than `--timeout` stops, with its children, and fails.
- **Interrupt**: Ctrl-C or SIGTERM stops the check that runs, and changes no checkbox.
- **Lock**: the lock of the repo is held only while the checkboxes are written, not while the checks
  run. The issue is read again before the write, so an edit during the run stays. Each result goes
  to the criterion with the same command.
- **Invalid lines**: an issue with a `check:` line that is not valid is refused before any check
  runs. [[sisyphus-lint]] reports the same lines.

A check runs any command that the issue file holds, with your permissions. Read the checks with
`--list` before you run the checks of an issue that someone else wrote, for example an issue from
an external tracker.

## Output

Before each check, `$ <command>` on stderr. Then one line for each check, with its status, its
duration, and its command. A failed check also shows its exit code and the last 20 lines of its
output:

```
pass      1.2s  go test ./...
fail        0s  test -f docs/sisyphus-run-checks.md
        exit code 1
2 checks: 1 passed, 1 failed. 1 criterion has no check. 1 checkbox changed in issues/open/fix-login-bug.md.
```

When a check fails, stderr then has `Error: 1 of 2 checks failed.` and the exit code is 1.

With `--list`, each criterion that has a check, with its checkbox and its command, and the number
of checks.

With `--json`, one object:

| Key | Value |
|---|---|
| `name`, `path` | The issue, and the path of its file from the repo root. |
| `dir` | The absolute path of the directory of the checks. |
| `passed`, `failed` | The number of checks that passed, and that failed or stopped at the time limit. |
| `manual` | The number of criteria without a check. |
| `changed` | The number of checkboxes that changed, or that would change with `--dry-run`. |
| `written` | `true` when the file was written. |
| `checks` | One object for each check: `criterion`, `command`, `line` (in the file), `done` (the checkbox before the run), `status` (`pass`, `fail`, `timeout`, or `not-run` with `--list`), `exit-code`, `duration-ms`, and `output` (the end of the output of a check that did not pass). |

## Examples

```bash
sisyphus run-checks fix-login-bug --list   # print the checks, and run nothing
sisyphus run-checks fix-login-bug --dir ../workspaces/fix-login-bug
sisyphus run-checks fix-login-bug --dry-run --json | jq -r '.checks[] | select(.status != "pass") | .command'
```

[[sisyphus-mcp]] gives the command as the tool `sisyphus_run_checks`. Without `execute: true`, the
tool only lists the checks.
