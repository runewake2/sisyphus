# sisyphus-dash

A web dashboard for a sisyphus issue tracker. A Go server reads the issue files and serves a Svelte
front end that is embedded in the binary. Build it with the Makefile at the root of the repo: the
front end must be built before `go build`, so a binary from `go install` alone serves no page.

```bash
make install                         # at the repo root: npm ci, vite build, go install of every command
sisyphus dashboard                   # http://127.0.0.1:8484, the issues of the current repo
sisyphus dashboard --port 8080
sisyphus-dash -issues ~/notes/issues -addr :9000
```

`sisyphus dashboard` finds the repo as every sisyphus command does, and runs `sisyphus-dash` with
the `issues/` directory of that repo. It finds `sisyphus-dash` on `PATH`, or beside the `sisyphus`
binary. Run `sisyphus-dash` itself for another address or a tracker without `issues/TEMPLATE.md`.

The server reads the tracker on each request when a file changed, so edits from `sisyphus` or an
editor show in the open page within a few seconds. It never writes to the tracker. The only file
that it writes is the groups file. Each tracker has its own groups file, below
`~/.config/sisyphus-dash/groups/`, unless `-groups` names another.

## Views

| View | What it shows |
| --- | --- |
| Backlog | The issues as `sisyphus list` sorts them, grouped by project, component, state, priority, size, type, or owner. Sub-issues nest under their parent. |
| Cloud | A force layout of the issues, clustered by component or project, with parent, depends-on, deferred-from, and body-mention links. |
| Graph | One issue, everything below it, and the path above it, as `sisyphus graph` draws it, with `--full` and a hide-closed mode. With no issue, the list of work trees. A timeline below the graph shows each issue as waiting (created to started) and active (started to closed or today), filled to its checklist progress. |
| Groups | Your saved groups, and proposed groups to keep: work trees, linked clusters, tags that cross components, and issues filed in one session. A group is a filter, a Backlog grouping, and a Cloud cluster mode. Add an issue to a group from its panel. |
| Activity | The issues that changed since you last looked, or in the last day, week, or month: closed, started, back to open, new, and edited. "Mark all as seen" moves the time, which this browser stores. The tab shows how many issues changed since then, and the Backlog marks them. |
| Stats | Counts, weekly throughput, the not-closed trend, priority by size, and age. Every filter applies except state. |
| Issue | The rendered Markdown of one issue, with its links, and the `check:` commands of its acceptance criteria with the result of the last `sisyphus run-checks`. It opens as a side panel from any view, or as a page. |

The dashboard shows checks and never runs them: `sisyphus run-checks` runs them and ticks the
criteria that pass. An invalid `check:` line shows as a problem of the issue, as `sisyphus lint`
reports it.

The filter bar is the same in every view, and the URL holds the view and the filters, so every
view can be bookmarked. Press `/` to search and `Esc` to close the panel.

The issue view has an Activity timeline: each commit on `main` that filed, moved, edited, or
changed the state of the issue file, with the dated lines of its Notes section
(`2026-10-23: text`, `- 2026-10-23, alice: text`, or `### 2026-10-23 — heading`). Changes that are
not yet committed on `main` do not show.

The start of an issue is the first commit on `main` of the tracker's git repo that moves its file
into `in-progress/`. An issue that went from open to closed directly has no start. When an issue
has a `creator` field, the issue view shows it, and Creator is a filter and a Backlog grouping.

A wikilink to an issue opens that issue in the dashboard. A wikilink to any other note opens it in
Obsidian, in the vault that `-vault` names.

## Development

```bash
make dev         # at the repo root: API on :8484 for this repo, Vite with hot reload on :5173
make dashboard   # build, then serve the dashboard of this repo
make test        # go test ./... and svelte-check
```

The packages are in `internal/dash/`. `internal/dash/tracker` reads the issues with the packages of
sisyphus: `internal/issues` for the names and the ready and blocked rules, `internal/issuefile` for
the frontmatter, `internal/wikilink` for links, and `internal/checks` for the acceptance checks. So
the dashboard shows each issue, and each of its problems, as `sisyphus list` and `sisyphus lint`
do. `-issues` names the `issues/` directory of a tracker.
