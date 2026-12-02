# AGENTS.md

Rules for AI agents that work in sisyphus.

**First, read [[CONTRIBUTING]] (`CONTRIBUTING.md`) completely.** It is the shared guide for humans and agents: the design log, decisions, versioning, the changelog, wikilinks, issues and `sisyphus`, the writing style, jj, and change descriptions. All of it applies to you.

This file adds the rules that apply only to agents. If this file and `CONTRIBUTING.md` do not agree, follow this file.

## Code host and main

- Do not push to the code host, and do not open or change pull requests or issues on it, unless a human asks you to.
- Do not move `main`. A human moves `main` and merges finished work, or asks you to do it.
- Track all work in `issues/` (see [[CONTRIBUTING#Issues]]).

## Versioning

**Agents never pick a version.** Write an unreleased changelog entry, and do not change `VERSION` or `CHANGELOG.md`: the merge queue gives the version when the work lands, and it only ever increments SHAME. Only a human bumps PROUD or DEFAULT (see [[CONTRIBUTING#Versioning]]).

## Writing style

Use Simplified Technical English (see [[CONTRIBUTING#Writing style]]) for all text that you write, including your reports to a human.

## Workspaces and bookmarks

Several agents can work in this repo at the same time. These rules keep their work apart.

### 1. Work in your own workspace

Each agent works in exactly one jj workspace, so that agents never edit the same working copy.

- Location: `../workspaces/sisyphus-<workspace-name>`
- `<workspace-name>`: 2–4 words in kebab-case that describe the objective.

```bash
mkdir -p ../workspaces
jj workspace add ../workspaces/sisyphus-<workspace-name> --name <workspace-name> -r main
cd ../workspaces/sisyphus-<workspace-name>
```

Do all of your edits, builds, and jj operations from inside that workspace. Do not edit files in the main checkout or in another agent's workspace. Do not run jj in the main checkout while a human works there.

### 2. Name your bookmark `samw/ai/<workspace-name>`

Put a bookmark on the head change of your work, and move it when you add changes:

```bash
jj bookmark create samw/ai/<workspace-name> -r @
jj bookmark set samw/ai/<workspace-name> -r @
```

Use this bookmark wherever `CONTRIBUTING.md` asks for a bookmark, for example in the `bookmark` field of an issue.

### 3. One linear line of changes per workspace, based on `main`

Within a workspace, keep exactly one chain of changes with exactly one bookmark on the head. Do not create side branches or merge changes. If you need an unrelated line of work, create a new workspace for it. If `main` moves ahead, rebase the whole chain onto it:

```bash
jj rebase -b samw/ai/<workspace-name> -d main
```

Base a workspace on another unmerged bookmark only when the new work needs that work. Say so in the change description.

### 4. Take an issue only if no other agent has it

Find the issues that you can take, and the issues that other workspaces have started:

```bash
sisyphus list --ready --state open
sisyphus claims
```

Then start the issue from your workspace:

```bash
sisyphus start <issue-name> --owner <you> --bookmark samw/ai/<workspace-name> --workspace <workspace-name>
```

`start` fails if another agent has the issue, in this workspace or in another one (see [[sisyphus-claims]]). Then select a different issue. Do not use `--take` unless a human tells you to.

### 5. Remove your workspace when the work is complete

The work is complete only when `main..samw/ai/<workspace-name>` is empty. Then remove the workspace from outside it:

```bash
jj workspace forget <workspace-name>
rm -rf ../workspaces/sisyphus-<workspace-name>
```

The changes and the bookmark stay in the repo. Never forget or delete a workspace of another agent.

### 6. Share the Go cache with the other workspaces

All workspaces use one Go build cache. Without `-trimpath`, Go puts the absolute path of the
workspace into each compiled package and test binary. Then the same code in two workspaces has two
cache keys, and each new workspace compiles and tests all packages again. With `-trimpath`, a
package that your change does not touch is a cache hit, also when another workspace built it.

Run each `go` command with `GOFLAGS=-trimpath`:

```bash
GOFLAGS=-trimpath go build ./...
GOFLAGS=-trimpath go vet ./...
GOFLAGS=-trimpath go test ./...
```

- Do not add `-count=1` to an ordinary check. It disables the test cache. Use it only to look for a
  flaky test. The merge queue runs each test one time with `-count=1` before work lands.
- Do not run `go clean -cache` or `go clean -testcache` unless a human tells you to. That removes
  the cache of all workspaces, and the next checks of all agents run in full.

## Agent checklist

Complete the checklist in [[CONTRIBUTING#Checklist for every change]]. Also:

- [ ] Working inside `../workspaces/sisyphus-<workspace-name>`
- [ ] Exactly one bookmark, `samw/ai/<workspace-name>`, on the head change
- [ ] One linear chain of changes in this workspace
- [ ] Go commands run with `GOFLAGS=-trimpath`, with no `-count=1` and no `go clean -cache`
- [ ] The issue was free before you started it
- [ ] No version changed: the change has an unreleased changelog entry
- [ ] No push and no change on the code host, unless a human asked
- [ ] Reports to humans use Simplified Technical English
- [ ] Once `main..samw/ai/<workspace-name>` is empty: workspace forgotten and its directory removed
