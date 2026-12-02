# 0007: The merge queue closes the issues that it merges

- Status: Accepted
- Date: 2026-12-02
- Version: [[unreleased-merge-queue-closes-issues]]

## Context

The implementer closed its issue, and then added it to the queue
([[0006-the-merge-queue-takes-the-tasks-of-a-queue]]). A closed issue said that the work was done
before the work merged. When a run left the work out, the issue stayed closed with work that was
not on any line. A human asked that the implementer gives the merge queue an issue in progress, and
that the merge queue closes the issue when the work is ready to merge.

## Decision

- A task can go to the merge queue in any state. The state that the run starts with comes from the
  tracker of the run, or from the entry of the queue, which now keeps it.
- After the merge queue puts the work of a bookmark on the line, it closes on the line each issue of
  the bookmark that was open or in progress when the run started, and that the line does not have
  closed. It runs `sisyphus close` in the scratch working copy, and adds a note with the bookmark and
  the line. A Resolution that the issue has stays.
- The close is in the version commit of the bookmark, `merge-queue: give versions to <bookmark>`, or
  `merge-queue: close the issues of <bookmark>` when the bookmark has no versions. The guard of
  [[0005-a-version-commit-changes-only-the-version-files]] permits the two paths of each issue file
  that moves.
- The checks run on the line with the close. So an issue closes only on a line that has its work and
  that passed the checks. A bookmark that the run leaves out has no close, and its issue stays in
  progress.
- An issue that the line does not have, or that `sisyphus close` refuses, is a warning in the
  report. The work merges, and a human closes the issue.
- `hephaestus watch` announces only a close. So `hephaestus queue` broadcasts `bookmark-ready` for
  each task that is not closed, with the id of the watcher, and the reviews start when the work goes
  into the queue.
- The implementer writes the Resolution, adds the issue to the queue, and does not close it.

## Alternatives considered

- **Close the issue in the working copy of the run, after the run.** The close would not be on the
  line, and `main` would get it only with a later commit. It would also close the issue of work that
  a human then rejects.
- **Close the issue after the checks, in a commit of its own.** The checks would not see the close,
  and a batch that splits would need the commit again for each half.
- **A separate commit for the close.** The jj line puts one bookkeeping commit after the work of each
  bookmark. A second commit would need a second rebase and a second guard.

## Consequences

- An issue is closed exactly when its work is on a line that passed the checks. When a human moves
  `main` to the line, `main` has the work and the close together.
- `issue-closed`, and with it `technical-docs`, comes when the tracker that `hephaestus watch` reads
  has the line, normally after a human moves `main`.
- The claim of the implementer stays until its workspace ends the work: the scratch working copy of
  the run does not release the claim of another workspace.
- An entry of the queue from before this change has no state. A run takes it as closed, as before.
