---
role: go-cache-trim
kind: tool
command: sh "$HEPHAESTUS_ROLE_DIR/trim.sh"
trigger: [request, schedule]
on-failure: needs-human
timeout: 10m
can-call-referendum: false
---

# Go cache trim

## Charter

Keep the Go build cache of the machine below a size limit, so that the builds and tests of many
workspaces do not fill the disk.

Go keeps each entry of its build cache for 5 days after its last use, and has no size limit. When
many agents build in many workspaces, the cache can grow to many GiB in less time. This role removes
the entries that were not used for the longest time, until the cache is below the limit. It removes
the entries not used for 72 hours first, then halves the age down to 2 hours. A removed entry is
only a cache miss, so the role never removes all of the cache as `go clean -cache` does, and the
test results that the workspaces share stay ([[AGENTS#6. Share the Go cache with the other workspaces]]).
It is a tool role: it uses no model. It does not remove workspaces, scratch copies, or the module
cache.

## Inputs

- A task message or a schedule. It trims the cache of the user that runs the worker
  (`go env GOCACHE`).
- The environment of the worker: `GO_CACHE_TRIM_MAX_MB` (the limit, 2048 MiB by default),
  `GO_CACHE_TRIM_MAX_AGE` (72 hours by default), and `GO_CACHE_TRIM_MIN_AGE` (2 hours by default).

## Outputs

- The size of the cache before and after, and the free space of its disk.
- Exit code 1 when the cache stays above the limit with only the entries of the last 2 hours. Then
  the work needs a larger limit or a larger volume, not a trim.
- The issue of the task, closed or stopped from the exit code.

## Works with

- `economist/compute`: reads how much storage the cache uses, and proposes the limit.
- `merge-queue`: makes many builds in its scratch copies, which fill the cache.

## Tools

`trim.sh` in the directory of this role file: `go env`, `du`, `find`, and `df`.

## Ask a human

- When the cache stays above the limit after a trim: a human gives a larger limit or moves
  `GOCACHE` to a larger volume.
- Before a change of the limit or of the ages: the limit is a cost of storage against the time of
  the builds.
