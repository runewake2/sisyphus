# 0035: lint reports on selected files

- Status: Accepted
- Date: 2026-12-03
- Version: [[unreleased-lint-changed-files]]

## Context

`sisyphus lint` checked the whole repo. In a repo with problems that an agent did not cause, the
agent could not tell whether its own files were valid ([[lint-changed-files]]). In one tracker of
704 Markdown files, lint gave 673 problems, and 17 of them were in issue files.

## Decision

- `lint` takes paths and `--changed-since <rev>`. With either one, it reports only the problems of
  the selected files, and the exit code is 1 only for a problem in a selected file.
- A path is a Markdown file or a directory, relative to the working directory or else to the repo
  root. An argument that is neither is an issue name, because an agent knows the names of its
  issues better than their paths.
- `lint` still reads every issue for the parent and depends-on graph. A cycle through a selected
  issue is reported on the first selected issue of the cycle, so that it is reported once.
- `--changed-since` uses `jj diff --from <rev> --to @` in a jj workspace, else `git diff <rev>` and
  the untracked files that git does not ignore. Both include the working copy.
- The summary line and the JSON give the counts of the selected files and of the repo.
- The MCP tool `sisyphus_lint` takes `paths` and `changedSince`. The server instructions tell an
  agent to lint the issue that it closed.

## Alternatives considered

- **Filter the output of a whole lint.** A cycle is reported on the file of its first issue, so a
  cycle through a selected issue would be lost when that file is not selected.
- **Lint only the selected issues, with no graph.** A cycle needs the other issues to be found.
- **Paths only, with no issue names.** The MCP server runs in the repo root, and an agent would
  have to know the state directory of the issue.

## Consequences

- An agent can check its own work in a repo that has other problems.
- CI keeps the whole-repo lint.
