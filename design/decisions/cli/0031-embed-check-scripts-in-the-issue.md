# 0031: Embed check scripts in the issue file

- Status: Accepted
- Date: 2026-11-19
- Version: [[unreleased-embedded-check-scripts]]

## Context

A `check:` line holds one command ([[0030-run-acceptance-checks-from-the-issue]]). Some criteria
need a script of several lines, for example one that starts a server and checks its state after a
restart. A one-line command for such a check is hard to read and to review. A human also needs to
run one check, not every check of the issue, while the work continues
([[embedded-check-scripts]]).

## Decision

- A `check:` line can link to a script instead of a command: `check: [[#<script-name>]]`.
- The scripts are in a `## Checks` section at the end of the issue. Each script is a `###`
  heading with its name, in lowercase kebab-case, and exactly one fenced code block.
- The language of the fence selects the interpreter: `sh`, `bash`, `nu`, or `python` (`python3`).
  sisyphus writes the script to a temporary file outside the repo, and runs
  `<interpreter> <file>` in the check directory.
- `run-checks --criterion <n>` and `--check <script>` select checks. Only the selected checkboxes
  change. A result goes back to the criterion with its number when that criterion still has the
  same check.
- A fence closes only with the same character and at least the same length, as in CommonMark, in
  every parser of sisyphus. So a script can hold a shorter fence.
- The template has a Checks section with a placeholder, and `edit <name> checks` adds the section
  to an issue that has none.

## Alternatives considered

- **A code block indented below the criterion.** The list of criteria becomes long, and the
  conditions are hard to read.
- **A file beside the issue, for example `<name>.checks.sh`.** It must move with the issue between
  state directories, and Obsidian, `show`, and the dashboards do not show it.
- **A plain name, `check: claims-survive-restart`.** A reader cannot follow it in Obsidian, and lint
  needs its own reference check. A heading link gets both from the wikilink resolver.
- **A shebang line to select the interpreter.** The fence language already tells Obsidian and the
  dashboards how to highlight the code, and an allowlist keeps the interpreters known.
- **`--match <text>` to select a criterion.** An edit of the criteria can make the same text select
  another item. Numbers and script names do not change with a rewording.

## Consequences

- The body of `show --json` holds the scripts, so an issue with long scripts costs an agent more
  context. `search` does not match the code of a script.
- The lint check of links reports a missing script as a `missing-heading` link too, and the check of
  criteria reports it once more with the fix.
- Resolution is no longer the last section of a new issue.
