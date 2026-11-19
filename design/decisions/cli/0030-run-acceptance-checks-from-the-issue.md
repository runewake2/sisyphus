# 0030: Run acceptance checks from the issue file

- Status: Accepted
- Date: 2026-11-19
- Version: [[unreleased-run-executable-acceptance-checks]]

## Context

Acceptance criteria were free text, and sisyphus did not read their checkboxes. To verify an issue,
an agent read each criterion, found a command that tests it, ran the command, and ticked the
checkbox with `sisyphus edit`. Many criteria are a command such as `go test ./...` or
`test -f docs/x.md`. That work costs tokens and gives nothing that a shell cannot give
([[run-executable-acceptance-checks]]).

## Decision

- An item of the Acceptance criteria section can have one line `check: `, with one command in a
  Markdown code span, indented below the item. The line stays visible in Obsidian and on GitHub.
- `sisyphus run-checks <name>` runs each check with `sh -c`, in order. Exit code 0 is a pass. It sets
  each checkbox to the result of its check, so a check that fails clears a tick. A criterion
  without a check does not change.
- The checks run in `--dir`, else in the `check-dir` metadata of the issue, else in the repo root.
  The command does not use another field of the issue to find the code.
- The lock of the repo is held only to write the checkboxes. The issue is read again under the lock,
  and each result goes to the criterion with the same command.
- Each check runs in its own process group, with a time limit (`--timeout`, 5 minutes by default).
  A timeout, an interrupt, or a cancel stops the whole group.
- `sisyphus lint` reports a `check:` line that run-checks cannot use.
- The MCP tool `sisyphus_run_checks` runs the checks only with `execute: true`. Without it, the
  tool lists the checks. It is the only tool with `openWorldHint: true`.

## Alternatives considered

- **The name `validate`.** `lint` already validates the shape of the issue files, and `validate`
  would read as the same thing.
- **A check in an HTML comment, `<!-- check: ... -->`.** Obsidian and GitHub hide it, so a reader
  cannot see what ticks the checkbox.
- **The first code span of the item text.** Criteria often name a command in prose that is not a
  check, for example "`sisyphus new` takes `--summary`".
- **Keep a tick after a later failure.** The checkbox would then tell what was true once, not what
  is true now.
- **Store the time and the output of each run in the issue.** Each run would change the file, and
  every tracker that commits issue changes would get a commit for each run.
- **Hold the lock while the checks run.** A check such as `go test ./...` can take minutes, and
  every other command of every workspace would wait for it.

## Consequences

- A check runs any command that the issue file holds, with the permissions of the user. An issue
  from an external tracker must get a review before its checks run. `--list` and the `execute`
  argument of the MCP tool make the review possible; there is no sandbox.
- A tracker whose issues are in another place than the code needs `--dir` or `check-dir`.
- A check must be repeatable: `run-checks` runs it again each time.
