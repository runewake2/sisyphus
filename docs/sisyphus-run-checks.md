# sisyphus run-checks

Run the check command of each acceptance criterion of an issue, and set each checkbox to the
result. A criterion that a script can verify then costs an agent no tokens.

## Usage

```bash
sisyphus run-checks <name> [--list [--verbose] | --dry-run] [--criterion <n>]... [--check <script>]...
                           [--dir <directory>] [--timeout <duration>] [--json]
```

`<name>` is an issue's full name, its file name, `[[issue-name]]`, `#issue-name`, or a path to the
issue.

## Flags

| Flag | Meaning |
|---|---|
| `--list` | Print the checks, and run nothing. |
| `--verbose` | With `--list`, also print the code of each script. |
| `--criterion` | Run only the check of the criterion with this number, from 1, as `--list` shows it. Repeat it, or give a comma-separated list. |
| `--check` | Run only the script with this name, and set the checkbox of each criterion that names it. Repeat it, or give a comma-separated list. |
| `--dry-run` | Run the checks, and change no checkbox. |
| `--dir` | The directory to run the checks in, relative to the working directory. |
| `--timeout` | The time limit of one check, as a Go duration such as `10m`. The default is `5m`. |
| `--json` | Print the result as JSON. |

## Behavior

A check is a line `check: `, indented below a checkbox item of the Acceptance criteria section
(see [[issue-format#Checks]]). It holds one command in backticks, or a link to a script of the
Checks section:

````markdown
- [ ] The tests pass.
  check: `go test ./...`
- [ ] A session survives a restart of the server.
  check: [[#session-survives-restart]]
- [ ] A user can log in once after a password reset.

## Checks

### session-survives-restart

```sh
set -e
./server --pid-file server.pid &
…
```
````

`run-checks` runs the checks in the order of the file, one at a time. It runs each command with
`sh -c`, with no standard input. It writes each script to a temporary file outside the repo, and
runs the file with the interpreter of the fence language: `sh`, `bash`, `nu`, or `python`
(`python3`, else `python`). Exit code 0 is a pass. After the last check, it records the result of each
criterion on its line (see [[issue-format#Checks]]):

- A pass sets `[x]` and the Tasks done date `✅ <date>`, the date that the check started to pass.
- A failure or a timeout clears the box, and sets `[failed:: <date>]`, the date that the check
  started to fail. An item in progress, `[/]`, keeps its box.
- Each run sets `[last-run:: <date>]`.

A check that passed before and fails now clears its checkbox. A criterion without a check, and a
cancelled criterion (`[-]`), do not change, and a cancelled criterion does not run. The dates are
dates in the local time zone, so a second run on the same day with the same result changes
nothing. When no criterion changes, the file is not written.

- **Selection**: `--criterion` and `--check` run only the checks that they select, and only
  their checkboxes change. `--check` runs a script that no criterion names too; its result has
  no checkbox. A number without a check, or a name without a script, is an error.
- **Directory**: `--dir`, else the `check-dir` key of the issue's `metadata`, relative to the repo
  root (a value that starts with `~/` is relative to the home directory), else the repo root. In a
  repo whose issues and code are in different places, set `check-dir` or give `--dir`.
- **Time limit**: a check that runs longer than `--timeout` stops, with its children, and fails.
- **Windows**: `sh` and `bash` come from `PATH`, else from Git for Windows, which does not put
  them on `PATH`. The `bash` of WSL does not count. `python` is the `py -3` launcher, else
  `python3` or `python`, but never the alias of the Microsoft Store. Without an interpreter, the
  check fails and its output tells what to install. A check runs in a job object, so a timeout
  stops its children too.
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

Before each check, `$ <command>` or `$ [[#<script>]] (<language>, <n> lines)` on stderr. Then one
line for each check, with the number of its criterion (`-` for a script that no criterion names),
its status, its duration, and its command or script. A failed check also shows its exit code and
the last 20 lines of its output:

```
 1. pass      1.2s  go test ./...
 2. fail        0s  [[#session-survives-restart]] (sh, 12 lines)
            exit code 1
            server.pid: no such file
2 checks: 1 passed, 1 failed. 1 criterion has no check. 2 criteria changed in issues/open/fix-login-bug.md.

Manual Checks Required:
 3. [ ] The Backlog view is easy to read on a narrow screen.
```

After a run of every check, "Manual Checks Required:" lists each criterion without a check, with
its number and its checkbox. A human or an agent evaluates these criteria and ticks them by hand.
A cancelled criterion is not in the list. A run with `--criterion` or `--check` has no list.

When a check fails, stderr then has `Error: 1 of 2 checks failed.` and the exit code is 1.

With `--list`, each criterion that has a check, with its number, its checkbox, its command or
script, and the results of its last run, and the number of checks. `--verbose` adds the code of each script.

With `--json`, one object:

| Key | Value |
|---|---|
| `name`, `path` | The issue, and the path of its file from the repo root. |
| `dir` | The absolute path of the directory of the checks. |
| `passed`, `failed` | The number of checks that passed, and that failed or stopped at the time limit. |
| `manual` | The number of criteria without a check. |
| `manual-criteria` | One object for each criterion without a check that is not cancelled: `number`, `criterion`, `line`, `done`, and `in-progress`. |
| `cancelled` | The number of cancelled criteria (`[-]`), which do not run. |
| `changed` | The number of criterion lines that changed, or that would change with `--dry-run`. |
| `written` | `true` when the file was written. |
| `checks` | One object for each check: `number` (of its criterion, from 1, or 0), `criterion`, `command` or `script` with its `language` and `lines` (and `code` with `--list --verbose`), `line` (in the file), `done` (the checkbox before the run), `in-progress`, `passing-since`, `failing-since`, and `last-run` (the results before the run), `status` (`pass`, `fail`, `timeout`, or `not-run` with `--list`), `exit-code`, `duration-ms`, and `output` (the end of the output of a check that did not pass). |

## Examples

```bash
sisyphus run-checks fix-login-bug --list   # print the checks, and run nothing
sisyphus run-checks fix-login-bug --dir ../workspaces/fix-login-bug
sisyphus run-checks fix-login-bug --check session-survives-restart
sisyphus run-checks fix-login-bug --criterion 2,4 --dry-run
sisyphus run-checks fix-login-bug --dry-run --json | jq -r '.checks[] | select(.status != "pass") | .command'
```

[[sisyphus-mcp]] gives the command as the tool `sisyphus_run_checks`. Without `execute: true`, the
tool only lists the checks. Its `check` and `criterion` arguments select checks, and `verbose`
returns the code of each script with the list.
