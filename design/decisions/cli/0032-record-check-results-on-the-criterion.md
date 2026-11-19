# 0032: Record check results on the criterion line

- Status: Accepted
- Date: 2026-11-19
- Version: [[unreleased-record-check-results-tasks-notation]]

## Context

`run-checks` set each checkbox to the result of its check, so an empty box meant "failed" or "not
run yet". A reader could not tell since when a check passed or failed, or when it last ran
([[record-check-results-tasks-notation]]). The repo and the trackers that use sisyphus are
Obsidian vaults, where Tasks reads every checkbox as a task, and Dataview reads inline fields.

## Decision

- A pass sets `[x]` and the Tasks done date `✅ <date>`: the date that the check started to pass.
- A failure sets `[failed:: <date>]`, a Dataview field: the date that the check started to fail.
- Each run sets `[last-run:: <date>]`, a Dataview field.
- The dates have no time. A second run on the same day with the same result changes nothing.
- The Dataview fields come before the Tasks fields, because Tasks reads its fields only at the end
  of the line.
- `[-]` (cancelled) is skipped. `[/]` (in progress) becomes `[x]` on a pass, and stays on a
  failure.
- The text of a criterion that sisyphus shows leaves out these fields.

## Alternatives considered

- **Keep the results in the state directory of the repo.** The results would not be in the issue,
  so another clone, Obsidian, and a dashboard that reads the files would not see them.
- **The Tasks cancelled date `❌` for a failure.** Tasks queries would read failed checks as
  cancelled.
- **A custom status, for example `[!]`, for a failure.** GitHub and other renderers show only
  `[ ]` and `[x]` as checkboxes.
- **An emoji for the last run, for example 🔄.** No plugin can query it, and it looks like the Tasks
  recurrence emoji 🔁.
- **A time with the last run.** Each run would change the file and make a commit.
- **The output of a failure, or the commit that a run tested, on the line.** The output is too long
  for a task line, and the commit changes with each run.

## Consequences

- A run changes an issue at most once a day for each criterion, so a scheduled run makes at most
  one commit for each issue a day.
- Tasks and Dataview queries can list the checks that fail, or that did not run for a week.
- The dates are of the local time zone. A run in UTC late in the day of a vault in another zone
  writes the date of the next day.
