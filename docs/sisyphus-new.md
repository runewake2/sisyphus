# sisyphus new

Create an issue from `issues/TEMPLATE.md`, in the directory of its state.

## Usage

```bash
sisyphus new <name> [flags]
sisyphus new --title "<title>" [flags]     # the name is made from the title
```

`<name>` is the new issue's full name: 2-6 lowercase words in kebab-case, for example
`fix-login-bug`, optionally below kebab-case directories, for example `web/auth/fix-login-bug`
(see [[commands#Naming an issue]]). The directories only group files: they do not make the issue
a sub-issue. Use `--parent` for that. Without `<name>`, sisyphus makes the name from `--title` the
way [[sisyphus-slug]] does: `--title "Fix the login bug"` gives `fix-login-bug`, or `fix-login-bug-2`
when that name is taken. A `<name>` that is title text, for example `"Fix the login bug"`, is an
error that gives the command to use instead.

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `-t`, `--title` | made from the file name | The title. `web/fix-login-bug` becomes "Fix login bug". |
| `-s`, `--state` | `open` | `open`, `in-progress`, or `closed`. |
| `-r`, `--resolution` | `completed` when closed | `completed` or `abandoned`. Only for a closed issue. |
| `-p`, `--priority` | `medium` | `critical`, `high`, `medium`, or `low`. |
| `-e`, `--effort` | `medium` | `small`, `medium`, `large`, or `x-large`. |
| `--tags` | none | Comma-separated tags. Built-in: `bug`, `feature`; any other tag works too. |
| `-b`, `--bookmark` | none | The jj bookmark of the work. |
| `--owner` | none, or `SISYPHUS_OWNER` with `--state in-progress` | The person or agent working on the issue. |
| `--approver` | none | The person or agent who accepts the issue when it closes. |
| `--workspace` | none | A jj workspace where work on the issue happens. |
| `--parent` | none | The parent issue, if this is a sub-issue. See [[sisyphus-parent]]. |
| `--depends-on` | none | Issues that must close first, comma-separated or with the flag more than once. See [[sisyphus-depends-on]]. |
| `-d`, `--deferred-from` | none | The issue or bookmark that deferred this work. |
| `--remote` | none | The URL of an external ticket. See [[sisyphus-remote]]. |
| `--start` | off | Start the issue at once: the state is `in-progress`, with the claim and the rules of [[sisyphus-start]]. Cannot be used with another `--state`. |
| `--summary` | none | The text of the Summary section. |
| `--context` | none | The text of the Context section. |
| `--criteria` | none | One acceptance criterion: an item `- [ ] <text>` of the Acceptance criteria section. Repeat the flag for each criterion, in order. More lines of the text go below the item, indented, for example a `check:` line. |
| `--out-of-scope` | none | The text of the Out of scope section. |
| `--notes` | none | The text of the Notes section. |
| `-m`, `--message` | none | With `--state closed`: the text of the Resolution section, as [[sisyphus-close]] `-m` writes it. Without `--state closed`, it is an error. |
| `--body` | none | The whole body of the issue, from a file, or from standard input with `-`, in place of the body of the template. Cannot be used with the section flags. |
| `--metadata` | none | `key=value` notes. Repeat the flag, or separate pairs with commas. |
| `--json` | Print the changed issue as JSON, as [[sisyphus-show]] `--json` does, with its path and the warnings. |

## Behavior

1. Checks the name: its shape, and that no issue in any state directory already has that full
   name. If another Markdown file anywhere in the repo has the same file name, ignoring case, it
   warns and lists those files, because a link to the bare file name is then ambiguous.
2. Checks the values: state, priority, effort, and resolution must be valid; `--resolution` is
   only allowed for a closed issue; `--parent` and `--depends-on` must name existing issues and
   cannot create a cycle; `--owner` and `--bookmark` are only for an issue that is not open;
   `--remote` must be a URL; `--title` must not be empty and must not
   have a line break, a tab, or another control character.
3. Copies `issues/TEMPLATE.md` from the repo, drops its instruction comments (the `#` lines at the
   top of the frontmatter) and the comment after the value of each field, and fills in the fields.
4. Sets `created` to today and, for a closed issue, `closed` to today.
5. Replaces `# <Title>` in the body with the title, and the text of each section with the text of
   its flag: `--summary`, `--context`, `--criteria`, `--out-of-scope`, `--notes`, and `-m` for the
   Resolution. A template without the section of a flag makes the flag an error. The text cannot
   have a heading that would split the section, as in [[sisyphus-edit]].
   With `--state closed` and the resolution `completed`, the `--criteria` items are checked: `- [x]`.
   `--body` replaces the whole body instead. It must have at least one `## ` section of the template,
   so that `edit` and `close` still find their sections. Without a `# ` heading, sisyphus adds one
   with the title; a `# ` heading in the body gets the title.
6. Writes the file to `issues/<state>/<name>.md`, and creates its subdirectories.

Value details:

- `--tags "Bug, scheduler ,,ui"` is written as `[bug, scheduler, ui]`: lowercase, spaces trimmed,
  empties dropped. Filters compare tags without regard to case.
  A tag with a space inside it, for example `needs review`, is an error: Obsidian reads `tags` as
  tags, and a tag is one word. Use `needs-review`.
- `--parent` and `--depends-on` are written as quoted wikilinks to the full name, for example
  `"[[web/some-epic]]"`, whichever form of the name you give.
- `--deferred-from` takes an issue (any form of its name), written as a quoted wikilink to its full
  name, or a bookmark (any other value with `/`), written as it is. A value without `/` that names no issue
  is written as a wikilink with a warning, because it is most often a typo.
- `--metadata` values are written quoted, with keys in sorted order:
  `{note: "first pass", session-id: "abc123"}`. A value can hold commas, colons, and quotes.

## Output

With `--json`, the changed issue as [[sisyphus-show]] prints it with `--json`, plus `path` (the file)
and `warnings` (a list; the warnings do not go to stderr then). See [[0.0.72]].

The path of the new file, for example `issues/open/fix-login-bug.md`.

Warnings:

- The issue has no tags. The warning names the built-in tags.
- The Summary, the Context, or the Acceptance criteria still hold only template text. The warning
  names the sections and their flags. Fill a section later with
  `sisyphus edit <name> <section> "<text>"`, or add to it with `--append`.
- The issue is in-progress but has no bookmark (only in a jj repo: a `.jj` directory at the root).
- The issue is in-progress, but some of its `depends-on` issues are not closed. The warning names
  them. The issue still starts.
- The parent issue, or an issue in `--depends-on`, is closed.
- Another Markdown file has the same file name, so a link to the bare file name is ambiguous.

## Examples

```bash
sisyphus new --title "Fix the login bug" --tags bug --priority high
sisyphus new fix-login-bug --tags bug --priority high
sisyphus new web/auth/fix-session-expiry --tags bug   # issues/open/web/auth/fix-session-expiry.md
sisyphus new add-dark-mode --title "Add a dark mode" --tags feature,ui --effort large
sisyphus new split-login-form --parent add-dark-mode --depends-on fix-login-bug
sisyphus new retry-backoff --state in-progress --bookmark ai/retry-backoff --owner alice
sisyphus new retry-backoff --start --owner alice --summary "Retry with a backoff." --criteria "A failed call retries."
sisyphus new --title "Fix the crash on an empty cache" --tags bug --state closed --owner alice --summary "Do not crash on an empty cache." --criteria "An empty cache gives an empty list." -m "Return early."   # work that is already done
sisyphus new add-export --tags feature --body issue-body.md
sisyphus new "$(sisyphus slug "Crash when the cache is empty")" --tags bug \
  --remote https://github.com/acme/widgets/issues/42 --context "Steps to reproduce: ..."
```
