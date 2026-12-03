# 0035: Warn on a close with criteria that do not hold

- Status: Proposed
- Date: 2026-12-03
- Version: [[unreleased-close-warns-about-criteria]]

## Context

[[sisyphus-run-checks]] keeps the result of each check on its criterion: the checkbox, the done date
for a pass, and `[failed:: <date>]` for a failure. `sisyphus close` did not read these results, so an
agent could close an issue whose checks fail, or that it never ran. A criterion without a check that
nobody ticked had the same problem. A run of the checks can take minutes.

## Decision

- A close with the resolution `completed` warns about each criterion that is not ticked and not
  cancelled. One warning lists the criteria with a check, with the date of a failure. A second
  warning lists the criteria without a check.
- The close continues. It does not refuse, and it has no `--force` flag.
- The close reads only the checkboxes and the result fields. It does not run the checks.
- An abandon gives no warning, because its criteria will never hold.
- A criterion that holds only the template text is not reported.

## Alternatives considered

- **Refuse the close unless `--force` is given.** A close already warns, and does not refuse, for
  open sub-issues and for issues that still depend on the issue. A refusal also stops a close that
  records work that is already done, and agents learn to add `--force` to every close.
- **Run the checks in the close.** A run can take minutes, and it can need a directory other than
  the root of the tracker. [[sisyphus-run-checks]] already does it when an agent asks.

## Consequences

- An agent sees the unmet criteria in the result of each close, and in the result of the MCP tool.
- A human must decide if a warning is enough. If agents ignore it, a later decision can make the
  close refuse.
