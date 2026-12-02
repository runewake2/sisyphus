# 0006: The merge queue takes the tasks of a queue

- Status: Accepted, amended by [[0007-the-merge-queue-closes-the-issues-that-it-merges]]: the
  implementer adds its task in progress, and the merge queue closes the issue on its line.
- Date: 2026-12-02
- Version: [[unreleased-merge-queue-takes-the-queue]]

## Context

`--batch` runs the checks once for a batch of bookmarks ([[0004-run-the-checks-once-for-a-batch]]),
but only within one run. The tool worker of the merge queue does one run for each request message.
When each agent asked for the merge of its own task, each run had one task, and many small changes
each cost a full run of the checks. A human asked that the merge queue combines the work that waits,
and tests the work with no conflicts together. The same human chose a batch of 8 for the role.

## Decision

- A queue of tasks is in the shared hephaestus directory of the repo, `merge-queue.json`. Every
  workspace sees it at once, also before its work merges, as with sisyphus claims. A change of the
  file takes a lock.
- `hephaestus queue <task>...` adds tasks that have a bookmark. Without tasks it lists the queue, and
  `--remove` takes tasks out.
- The implementer adds its task when it closes the issue, and again after a fix of work that a run
  left out. A human chose this.
- Each entry keeps the bookmark and the dependencies of its task. The implementer closes the issue in
  its own workspace, so a run in another working copy does not have the issue until the bookmark
  merges. A run reads the issue when its tracker has it, and otherwise merges from the entry.
- `hephaestus merge-queue --queued` takes every task that waits, marks it `running` with the name of
  the run, and merges it with the tasks of the request. A second run at the same time takes none of
  them.
- At the end of a run, each task that it merged or left out leaves the queue: a task that fails does
  not cost the checks of each later run. The notes of the task tell why, as before. An agent adds it
  again after a fix. When the run cannot happen, its tasks wait again.
- A task that a run took can be added again. It then waits for a later run, with its new work.
- The role `merge-queue` runs with `--queued --batch 8`, on a request or a schedule. This is the
  choice of a human that [[0004-run-the-checks-once-for-a-batch]] asked for.

## Alternatives considered

- **The worker combines the request messages that wait.** It keeps the rule that a human or an agent
  gives the set. But the worker closes or stops each request from one exit code, so a request whose
  tasks all merged stops for a human when a task of another request fails.
- **A metadata key on the issue, for example `merge=queued`.** An issue file changes in the working
  copy of one workspace. A merge queue in another directory does not see the key until the bookmark
  merges.
- **Keep a task that fails in the queue.** Each later run would test it again, and fail again.

## Consequences

- One run of the checks can test the work of up to 8 bookmarks. A bookmark that fails costs about two
  more runs for each halving of its batch.
- The merge queue now chooses which tasks of the queue go into a run: all that wait. The implementer
  chooses what goes into the queue, when it closes the issue. A human can add or remove tasks.
- A task goes into the queue when its issue closes, before the reviewers record their results. The
  checks of the merge queue gate the merge; a human reads the reviews before moving `main`.
- A run that a process kill stops leaves its tasks `running`. `hephaestus queue` shows them, and
  `hephaestus queue <task>` puts them back.
- hephaestus has no scheduler daemon yet. Until it has one, a request or a cron job starts the run.
