# 0035: new fills the sections of the template from flags

- Status: Accepted
- Date: 2026-12-03
- Version: [[unreleased-new-complete-issue]]

## Context

`sisyphus new` filled only the Context section. An agent had to run one `edit` for each other
section, and in practice it did not, so issues kept the template text ([[new-complete-issue]],
[[lint-template-placeholders]]). Agents also record work after it is done, and `new` could not write
the Resolution or check the criteria.

## Decision

- `new` has one flag for each section of the template that the commands know by name:
  `--summary`, `--context`, `--criteria`, `--out-of-scope`, `--notes`, and `-m` for the Resolution.
- `--criteria` is repeatable. Each use is one item `- [ ] <text>`, and more lines of the text go
  below the item, indented, so that a criterion can have a `check:` line. A closed and completed
  issue gets checked items.
- `-m` needs `--state closed`, as in `update`.
- `--body` takes the whole body from a file or from standard input, for any template. The body must
  have at least one section of the template. It cannot be used with the section flags.
- `--start` makes the issue in progress, with the claim of `start`.
- `new` warns when it makes an issue without tags, and when the Summary, the Context, or the
  Acceptance criteria hold only template text. The warnings name the flags that fill them.
- The `sisyphus_new` MCP tool has the same arguments. `criteria` is a list of strings, because a
  criterion can have a comma.

## Alternatives considered

- **A generic repeatable `--section <heading>=<text>`.** It works with any template, but an agent
  must know the headings, and `--criteria` needs its own item form. `--body` covers a template with
  other sections until [[multiple-issue-templates]] decides how templates name their sections.
- **Refuse an issue with template text.** A script that makes an issue and fills it later would
  break. A warning is enough for an agent that reads the warnings.

## Consequences

- One command makes a complete issue, also for work that is already done.
- A plain `sisyphus new <name>` prints two warnings. A script that wants no warning gives the flags.
- A template that renames a section makes its flag an error that lists the sections of the template.
