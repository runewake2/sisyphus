# Unreleased: agents share the Go cache between workspaces

- Date: 2026-12-02
- Bookmark: samw/ai/shared-go-cache
- Components: agents, hephaestus, docs
- Changelog: Agents run Go with `GOFLAGS=-trimpath`, so that all workspaces share the build and test cache. The roles `repo-check` and `merge-queue` use `-trimpath`, and the merge queue runs each test one time with `-count=1`. The agent guide tells other repos how to do the same.

## Summary

Each agent works in its own workspace at its own path. Go put that path into each compiled package
and test binary, so a check in a new workspace compiled and tested all packages again. With
`-trimpath`, a package that a change does not touch is a cache hit.

## Changes

- `AGENTS.md`: a new rule, "Share the Go cache with the other workspaces", and a line in the
  checklist.
- `docs/agent-guide.md`: a new section, "Build caches and workspaces".
- `hephaestus/roles/repo-check.md`: `go vet -trimpath`.
- `hephaestus/roles/merge-queue.md`: `go vet -trimpath`, and `go test -trimpath -count=1`, so that
  the cache does not hide a flaky test before work lands.

## Issues

- Closed [[share-go-cache-between-workspaces]].

## Notes

Tested with `internal/hephaestus/watch`: with `-trimpath`, a copy of the workspace at a different
path gave `(cached)`. Without `-trimpath`, the test ran again. No test reads source paths.
