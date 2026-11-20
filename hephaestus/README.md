# hephaestus

hephaestus is a worker manager: it provisions and manages agents, each with one role, and gives
them sisyphus issues to resolve. It depends on sisyphus, and uses sisyphus issues as its record of
work. It is a separate project that lives beside sisyphus, in this directory of the sisyphus repo.

> **Status:** early. Delegation, the message queue, tool and AI agents, referendums, the merge
> queue, and the versioning tools work; the scheduler daemon does not exist yet. [[agent-delegation]]
> is the design, and [[delegate-issues-to-agents]] is the first epic.

Its command is `cmd/hephaestus`, beside `cmd/sisyphus` and `cmd/sisyphus-mcp`, in the one Go module
of the repo, and its packages are in `internal/hephaestus/`. It reads and changes issues only through
the `sisyphus` command. It shares only the file format packages with sisyphus, `internal/markdown`,
`internal/issuefile`, and `internal/wikilink`, and a test checks it
([[0006-hephaestus-uses-the-shared-file-format-packages]]). This directory holds its docs and its role
files. It runs as a CLI tool, `hephaestus`, and as a background scheduler daemon that starts the
workers on their triggers.

## hephaestus and sisyphus

The two tools must not overlap:

| sisyphus | hephaestus |
|---|---|
| A tool to interact with issues: create, change, find, link, and check them. | A worker manager: provisions agents, starts them, gives them work, and records their runs. |
| Knows nothing about roles, agents, or runners. | Knows the roles, and runs the agents. |
| Gives hephaestus data: fields, `metadata`, claims, filters, and JSON. | Uses only the sisyphus CLI or `sisyphus-mcp` to read and change issues. |

All agent-specific work is in hephaestus. The only sisyphus work that hephaestus can ask for is
generic issue data that any client can use, for example a filter on a `metadata` key. See
[[0029-sisyphus-does-not-manage-agents]].

The short names of the two commands are `forge` (hephaestus, the god of the forge) and `sis`
(sisyphus): symlinks, as the Aliases section of the [repo README](../README.md) shows. The docs and
the role files keep the full names.

## Commands

Install it with `go install github.com/runewake2/sisyphus/cmd/hephaestus@latest`, or build it with
`go build ./cmd/hephaestus` at the root of the repo. Every command takes `-C <directory>`,
as `git -C` does.

| Command | What it does |
|---|---|
| `hephaestus roles` | List the roles of `hephaestus/roles/<role>.md`, and report every problem of a role file ([[role-file]]). |
| `hephaestus delegate <issue> <role>` | Delegate an issue to a role: `sisyphus update <issue> --metadata delegate=<role>`. `--clear` removes it. |
| `hephaestus tasks <role>` | List the tasks of a role that can start now; `--all` in every state. |
| `hephaestus merge-order <task>...` | Print the order in which the merge queue merges the work of a set of tasks, with the reason for each place. `--onto` gives the base (default `main`); `--json` prints it as JSON. |
| `hephaestus messages serve` | Run the message queue of the repo: a service on 127.0.0.1 that every workspace of the repo finds, with an append-only log ([[0001-a-local-service-with-an-append-only-log]]). |
| `hephaestus messages send` | Send a message `--to <worker>`, `--role <role>` (`--all` for every worker of it, or of every role of a family such as `formatter`; without `--all`, a family reaches no worker, and send warns), or `--broadcast` (once to each listening role), with `--kind`, `--issue`, and `--data`. |
| `hephaestus messages receive`, `ack` | Print the messages that wait for a worker (`--as`, default `SISYPHUS_OWNER`), and acknowledge them, so that they do not come again. |
| `hephaestus messages listen -- <command>` | Run a command for each message of a worker, as a tool agent does; exit code 0 acknowledges the message. |
| `hephaestus messages renew <id>...` | Renew the leases of messages that a worker still handles: its keep-alive. `agent run` and `messages listen` renew by themselves. |
| `hephaestus messages workers` | List the workers, when each last spoke to the queue, and the messages that each holds. |
| `hephaestus messages log` | Print every message of the log, also when the service does not run. |
| `hephaestus agent run <role>` | Run a worker of a tool role: for each task message, claim its issue, run the command of the role, and close or stop the issue from the exit code. For a notice (a broadcast, or a message to every worker of a role), record the result in the Notes of its issue, and change no state. No model call ([[0003-a-tool-agent-runs-its-command-for-each-message]]). |
| `hephaestus agent run <ai-role> --runner <command>` | Run a worker of an AI role: the runner (for example `claude -p --agent {role}`) gets the prompt of each task. Never without a runner. Each task stops at its time limit (`--task-timeout`, 1h by default) and token limit (`--max-tokens`), and the tokens and cost of each run go into the Notes of its issue. Each task runs in a workspace of its own (`--workspaces`, `--bookmark-prefix`), which is removed when the task is done. |
| `hephaestus agent export claude` | Write a Claude Code subagent in `.claude/agents/` for each AI role; `--check` tells whether they are in sync with the role files. |
| `hephaestus agent review <role>` | Run a tool role as a referendum reviewer, and print its ballot: `yes`, `no`, or `modify` with the changes that it made. |
| `hephaestus agent trial <role> <issue>` | Try a role on one issue, as a dry run, in a scratch copy of `--onto`: the same steps and limits as `agent run`, but nothing reaches the repo or the message queue. It prints what the role did, what it changed, the messages it would send, and its time, tokens, and cost, and adds them to `trials.jsonl`. `--notice <kind>` gives the issue as a broadcast, `--keep` keeps the copy. An AI role needs `--runner`. |
| `hephaestus agent trials [<role>...]` | List the recorded trials, to compare the roles. |
| `hephaestus referendum call <issue>` | Let role agents vote on the implementation of an issue: `--question`, `--required` and `--optional` reviewers, and `--runner` for AI reviewers. Each reviewer votes in a scratch worktree. It runs the rounds and the modification gates to the result, and records each round in the issue and in `referendums/<id>.md` ([[referendum]]). Exit code 0 only when it passes. One that times out (`--timeout`, 1 hour by default) or is stopped fails, and the issue stays open. |
| `hephaestus referendum decide <issue> passed\|failed` | Decide a referendum as a human: after `no-result`, or to overrule its result, with `--reason`. |
| `hephaestus files [<pattern>...]` | Print the files of the working copy, or with `--changed` the files that the work since `--base` (`HEPHAESTUS_BASE`, or `main`) changes, for a tool role: `--exclude`, `-0` for `xargs -0`, and `--root`. |
| `hephaestus queue [<task>...]` | Add tasks to the queue of the merge queue, in the shared directory of the repo, so that every workspace sees them at once. Without tasks, list the queue; `--remove` takes tasks out ([[0006-the-merge-queue-takes-the-tasks-of-a-queue]]). For a task that is not closed, it broadcasts `bookmark-ready`, so that the reviews start. |
| `hephaestus merge-queue <task>...` | Make one linear history from the work of a set of tasks, onto a new bookmark `merge-queue/<date>`: merge each bookmark in the order of `merge-order`, renumber decision records, give the versions, and run `--checks`, once for each bookmark, or once for a batch with `--batch` ([[0004-run-the-checks-once-for-a-batch]]). `--queued` also takes every task that waits in the queue. It closes each issue that is open or in progress on the line, in the version commit of its bookmark ([[0007-the-merge-queue-closes-the-issues-that-it-merges]]). It merges with the VCS of the repo: jj in a jj repo, git in a git repo ([[0002-merge-with-jj-in-a-jj-repo]]). It rebases each merged bookmark onto the line, and the report gives the command that puts the bookmarks back ([[0003-rebase-the-bookmarks-of-the-tasks]]). It never moves `main` ([[0001-merge-with-git-in-a-scratch-worktree]]). Exit code 2 when it left work out, so a script and its worker can tell that from success. |
| `hephaestus watch` | Broadcast `bookmark-ready` (when the bookmark has work that `--onto` does not have) and `issue-closed` when an issue closes, and `bookmark-ready` again when the bookmark of a closed issue moves; each once. The first run only records the state. `--once`, or every `--every`. |
| `hephaestus status` | Show what needs a human: issues tagged `needs-human`, referendums that run, are overdue, failed, or have no result, live and stopped workers, the messages that wait and whether a live worker can take them, and the last line of the merge queue with the recommendation of the release manager. `--json`. |
| `hephaestus doctor <issue>` | Diagnose the task of one issue, and say what makes it run again: an owner that stopped, a task message that no one will take, a delegated issue with no task message, a referendum past its deadline, or a bookmark that does not exist. It changes nothing. Exit code 2 when there are findings. `--json`. |
| `hephaestus kick <issue>` | Make a stuck task run again, for example after a crash or exhausted API keys: reopen the issue, remove `needs-human`, and send the task back to its role (`--role`, `--reason`). When a task message already waits, it sends no second one. It refuses a task that a live worker holds, without `--force`, and it never starts a worker. |
| `hephaestus evict <worker>` | Break glass for a worker that loops and never releases its lease — the one case kick refuses. The queue drops the worker's leases (its messages are deliverable at once); the worker's next keep-alive stops its task with every program it started, releases the issue (open, no `needs-human`), does not acknowledge the message, and ends. Always needs `--force`; without it, evict only shows what it would do. `--reason` goes into the Notes of the issue. |
| `hephaestus version list` | List the unreleased changelog entries, in the order that `assign` uses by default. |
| `hephaestus version assign [<entry>...]` | Give the next SHAME versions to unreleased changelog entries, in the given order: move each to `changelog/<version>.md`, add the `CHANGELOG.md` entry, set `VERSION`, and change every link to it. `--dry-run` and `--json` show the plan. |
| `hephaestus decisions renumber [--onto main]` | Give a new number to each decision record that has the number of another one in its directory and that the base does not have, and change every link to it. `--dry-run` and `--json` show the plan. |

The merge queue runs `version assign` and `decisions renumber` as it lands work: versions come
from the merge queue ([[0001-versions-come-from-the-merge-queue]]).
A human who lands work by hand runs them too.

## Layout

```
cmd/hephaestus/        The hephaestus command, beside cmd/sisyphus and cmd/sisyphus-mcp
internal/hephaestus/   Its packages
hephaestus/
  README.md            This page
  roles/               One role file for each role: <role>.md, or <family>/<variant>/role.md with
                       its implementation, for example roles/formatter/golang/
```

hephaestus shares the issues and the design log of the repo with sisyphus
([[0002-one-tracker-and-one-design-log-for-both-projects]]): its issues are in
`issues/<state>/hephaestus/`, its design documents in `design/hephaestus/`, and its decision
records in `design/decisions/hephaestus/`. The rules of the repo apply ([[AGENTS]] and
[[CONTRIBUTING#hephaestus]]).
