---
role: merge-queue         # The id of the role: the name of this file, and the value of metadata delegate.
kind: tool                # ai: a model does the work. tool: a program does it, with no model.
command: hephaestus merge-queue --from-message --queued --batch 8 --checks 'test -z "$(gofmt -l .)" && go vet -trimpath ./... && go test -trimpath -count=1 ./... && go run ./cmd/sisyphus lint'
trigger: [request, schedule] # request, close, or schedule, or a list of them.
on-failure: needs-human   # needs-human, or an AI role that gets the work that the tool cannot do.
can-call-referendum: false
---

# Merge queue

## Charter

Make one linear history from a set of tasks.

The merge queue merges the bookmark of each task, one at a time, in the order of [[merge-order-planner]], onto one line based on `main`, and gives each
unreleased changelog entry its version as the work lands. It never moves `main`, never pushes, and
does nothing else ([[agent-delegation#Merge queue]]).

## Inputs

- The queue of the repo: the tasks that agents and humans add with `hephaestus queue <task>`, each a
  sisyphus issue with the bookmark of its work. The issue can be in progress. Each run takes every task that waits, and tests the
  work in batches of 8, so that work with no conflicts shares one run of the checks
  ([[0006-the-merge-queue-takes-the-tasks-of-a-queue]]).
- A task message, or a schedule. The data of a message can add tasks, for example
  `{"tasks": ["fix-login-bug", "add-dark-mode"]}`, and optionally give `onto`, `name`, `checks`, and
  `batch`. A message with no data takes only the queue.
- The base of the merge, normally `main`.

## Outputs

- A bookmark `merge-queue/<date>` with the merged work of every task that it could merge, in one
  line.
- Each merged bookmark, rebased onto that line. A bookmark that the run leaves out does not change.
- The versions of the unreleased changelog entries (`hephaestus version assign`), and decision
  records with unique numbers (`hephaestus decisions renumber`).
- The close of each issue that is open or in progress when the run starts, on the line, in the
  version commit of its bookmark, with a note
  ([[0007-the-merge-queue-closes-the-issues-that-it-merges]]). An issue whose work the run leaves
  out does not close.
- A report in the `Notes` of each task: its place in the order, what was renumbered, or why its
  work was left out.
- Exit code 0 when the work of every task is in the line, and 2 when it left work out. Exit code 2
  stops the request for a human, with the report in its `Notes`, also when the line was made.

## Works with

- `implementer`: makes the bookmarks that it merges.
- `engineer`: gets each conflict that it leaves out, and resolves it on a bookmark of its own.
- `release-manager`: gets its `merge-queue-done` broadcast, and checks the line for the human who moves `main`.

## Tools

- `hephaestus merge-queue`, which uses `merge-order`, `version assign`, and `decisions renumber`.
- jj, in a scratch workspace of the repo, in a jj repo; git, in a scratch worktree of the git
  directory, in a git repo.
- The checks of the repo: `gofmt`, `go vet`, the tests, and `sisyphus lint`.
- `sisyphus` to read the tasks, to close them on the line, and to record the report.

## Ask a human

- A conflict that is not mechanical, for example two changes of one function: leave that bookmark
  out, record the conflict in its tasks, and send a `conflict` message to the `engineer` role.
- A check that fails after a rebase: leave the task out, with the output in its `Notes`.
- A cycle of dependencies between the tasks.
- A bookmark with immutable commits: leave it out, because the merge queue cannot rebase it.
