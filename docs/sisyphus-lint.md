# sisyphus lint

Check every issue and every wikilink in the repo at once, or only in some files, and write nothing.

## Usage

```bash
sisyphus lint [<path>...] [--changed-since <rev>] [--json]
```

## Flags

| Flag | Meaning |
|---|---|
| `<path>` | Report only the problems of these files. A path is a Markdown file or a directory, relative to the working directory or to the repo root, or an issue name. |
| `--changed-since` | Report only the problems of the Markdown files that changed since the jj or git revision that it names, with the changes of the working copy. |
| `--json` | Print the result as JSON: the counts and the list of problems. |

## Behavior

For each issue file in `issues/open`, `issues/in-progress`, and `issues/closed`, also in
subdirectories:

- The file can be read: it starts with YAML frontmatter.
- Each frontmatter line is one `key: value` field, and a value that opens a quote, `[`, or `{`
  closes it. These are the same checks as the warnings of `list`, `search`, and `show` (see
  [[0012-warn-about-invalid-issues-on-read]]).
- `state` matches the state directory.
- `priority`, `effort`, and `resolution` hold valid values.
- The full name is in one state directory only.
- No tag contains a space.
- `parent` names one existing issue, and the chain of parents above it does not come back to the
  issue.
- Each `depends-on` entry names one existing issue that is not the issue itself, and the
  dependencies do not come back to the issue.
- Each `check:` line of the Acceptance criteria section is indented below a checkbox item, is the
  only check of that item, and holds exactly one command in backticks or a link `[[#<script>]]` to
  a script of the Checks section that exists (see [[issue-format#Checks]]). Each script has a
  lowercase kebab-case name that no other script has, exactly one code block, a closing fence, and
  the language `sh`, `bash`, `nu`, or `python`. The problem has the line of the file.

A cycle of parents or of dependencies is reported once, on the file of its first issue in sort order,
as the issues in order: `its dependencies form a cycle: a → b → c → a`.

For each Markdown file in the repo: every wikilink is `ok`, the same check as [[sisyphus-links]].
A frontmatter link that does not resolve, for example a `parent` that does not exist, is reported
by both checks.

### Selected files

With paths or `--changed-since`, `lint` reports only the problems of the selected files. Use it to
check your own work in a repo that has other problems. The two forms can be used together; `lint`
checks the files that either one selects.

- A directory selects each Markdown file below it. An ignored file is never selected.
- An argument that is not a file or a directory is an issue name, as in [[sisyphus-show]].
- `--changed-since` runs `jj diff --name-only --from <rev> --to @` in a jj workspace. Else it runs
  `git diff --name-only <rev>` and `git ls-files --others --exclude-standard`, so a new file that git
  does not track is selected too. A deleted file and a file that is not Markdown are not selected.
- `lint` still reads every issue for the parent and depends-on graph. A cycle through a selected
  issue is reported on the first selected issue of the cycle.

`lint` never writes to a file. It does not repair problems: use [[sisyphus-update]] (which corrects
a `state` field that does not match its directory) or edit the file by hand.

## Output

One line for each problem, sorted by file:

```
design/notes.md:3: the link [[nowhere-at-all]] is missing
issues/open/fix-login-bug.md: its priority 'urgent' is not one of: critical, high, medium, low
issues/open/fix-login-bug.md: its depends-on entry 'old-cache-layer' does not exist
issues/open/auth-epic.md: its dependencies form a cycle: auth-epic → fix-login-bug → auth-epic
```

and then, on stderr, `Error: 4 problems in 62 issues and 148 Markdown files.` The exit code is 1.

With no problem, one line on stdout, for example `62 issues and 148 Markdown files: no problems.`,
and exit code 0.

For selected files, the counts are of the selected files, and the line also gives the counts of the
repo, for example `1 issue and 2 Markdown files selected of 62 issues and 148 Markdown files in the
repo: no problems.` The exit code is 1 only for a problem in a selected file.

With `--json`, one object: `issues` and `documents` (the counts), and `problems`, a list of objects
with `file`, `line` (only for a link or a `check:` line), and `problem`. For selected files, it also
has `selected: true`, and `repo-issues` and `repo-documents`, the counts of the repo. The exit code is the same as without
`--json`.

## Examples

```bash
sisyphus lint
sisyphus lint fix-login-bug design/notes.md
sisyphus lint --changed-since main
sisyphus lint --json | jq -r '.problems[].file' | sort -u
```

The CI workflow of this repo runs `sisyphus lint` next to `go test`.
