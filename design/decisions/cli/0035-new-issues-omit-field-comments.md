# 0035: New issues omit the field comments of the template

- Status: Accepted
- Date: 2026-12-03
- Version: [[unreleased-new-omits-template-comments]]

## Context

[[strip-frontmatter-comments]] asked where the comments of the template must stay. The issue template has a comment after the value of each field. `sisyphus new` kept these comments,
so each issue repeated the documentation of every field. Each read of an issue, by a person or an
agent, was longer. A change to a comment in the template changed only the new issues.

## Decision

- `sisyphus new` removes the comment after the value of each frontmatter field, and the spaces
  before it. It also drops the `#` lines at the top of the frontmatter, as before.
- The template keeps its comments. They document the fields for a person who reads the template.
- An existing issue keeps its comments. A command that changes a field keeps the comment of that
  field in its column, as before.
- No option keeps the comments in a new issue.

## Alternatives considered

- **A template option that keeps the comments.** No repo needs it now. [[issue-format]] and the
  template describe the fields. Add an option when a repo asks for one.
- **Remove the comments from existing issues on each write.** A command would change lines that it
  does not set, and each diff would grow. A repo can remove the comments by hand.

## Consequences

- New issues are shorter, and all new issues agree with the current template.
- Old and new issues have different frontmatter, until a repo removes the old comments by hand.
- [[multiple-issue-templates]] must apply the same rule to each template.
- [[strip-frontmatter-comments]] keeps the work to remove the comments from existing issues.
- [[migrate-command]] must add a missing field without its template comment.
