# Unreleased: a role keeps the Go build cache below a size limit

- Date: 2026-12-02
- Bookmark: samw/ai/shared-go-cache
- Components: hephaestus
- Changelog: A new tool role, `go-cache-trim`, removes the Go build cache entries that were not used for the longest time, until the cache is below `GO_CACHE_TRIM_MAX_MB` (2048 MiB by default). A schedule or a request starts it. It fails when the builds of the last 2 hours alone are above the limit.

## Summary

Go keeps each build cache entry for 5 days after its last use, and has no size limit. With many
workspaces, the cache filled a 20 GB disk. `go clean -cache` frees the disk, but all checks then run
in full. This role removes only the oldest entries, so the cache that the workspaces share stays.

## Changes

- `hephaestus/roles/go-cache-trim/role.md` and `trim.sh`: the role. It removes the entries not used
  for 72 hours, then halves the age down to 2 hours, until the entries are below the limit. Go sets
  the mtime of an entry in use one time each hour, so the role never removes an entry in use.
- `design/hephaestus/agent-delegation.md`: the role in the table of roles.

## Issues

- Closed [[go-cache-trim-role]].

## Notes

hephaestus has no scheduler daemon yet. Until it has one, start the role with a cron job, for
example `GO_CACHE_TRIM_MAX_MB=3072 sh hephaestus/roles/go-cache-trim/trim.sh` each hour.
