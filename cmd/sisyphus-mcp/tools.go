package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// toolBehavior is what a client can know about a tool before it calls it (see mcp.ToolAnnotations).
// readOnly tools change no file. A destructive tool can replace or remove what is there, for example a
// field, a section, or a close; the other tools only add. An idempotent tool gives the same result
// when it is called again with the same arguments.
type toolBehavior struct {
	title                                        string
	readOnly, destructive, idempotent, openWorld bool
}

var toolBehaviors = map[string]toolBehavior{
	"sisyphus_show":       {title: "Show an issue", readOnly: true, idempotent: true},
	"sisyphus_list":       {title: "List issues", readOnly: true, idempotent: true},
	"sisyphus_search":     {title: "Search issues", readOnly: true, idempotent: true},
	"sisyphus_graph":      {title: "Draw the graph of an issue", readOnly: true, idempotent: true},
	"sisyphus_claims":     {title: "List the claims of the workspaces", idempotent: true}, // prune removes stale claims
	"sisyphus_slug":       {title: "Make a name for a new issue", readOnly: true, idempotent: true},
	"sisyphus_resolve":    {title: "Resolve a wikilink", readOnly: true, idempotent: true},
	"sisyphus_links":      {title: "Check the links of a document", readOnly: true, idempotent: true},
	"sisyphus_lint":       {title: "Check the repo", readOnly: true, idempotent: true},
	"sisyphus_new":        {title: "Create an issue"},
	"sisyphus_start":      {title: "Start an issue", idempotent: true},
	"sisyphus_close":      {title: "Close an issue", destructive: true, idempotent: true},
	"sisyphus_abandon":    {title: "Abandon an issue", destructive: true, idempotent: true},
	"sisyphus_update":     {title: "Update an issue", destructive: true, idempotent: true},
	"sisyphus_edit":       {title: "Edit a section of an issue", destructive: true},
	"sisyphus_rename":     {title: "Rename an issue", destructive: true},
	"sisyphus_parent":     {title: "Set the parent of an issue", destructive: true, idempotent: true},
	"sisyphus_depends_on": {title: "Change the dependencies of an issue", destructive: true, idempotent: true},
	"sisyphus_remote":     {title: "Set the remote of an issue", destructive: true, idempotent: true},
	"sisyphus_init":       {title: "Set up issue tracking", destructive: true, idempotent: true}, // force replaces the template
	"sisyphus_run_checks": {title: "Run the checks of an issue", destructive: true, openWorld: true},
}

// openWorld and closedWorld are the values of OpenWorldHint. Only a tool that runs the commands of an
// issue acts outside the files of the repo.
var openWorld, closedWorld = true, false

// addTool adds a tool to server. Without o.allowDir, its input schema has no dir argument: small
// models fill an optional dir with words of its description, and the call fails
// ([[mcp-hide-dir-argument]]). The tools then act on the directory of the server.
func addTool[In any](server *mcp.Server, o serverOptions, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, any]) {
	behavior, ok := toolBehaviors[tool.Name]
	if !ok {
		panic("no behavior for the tool " + tool.Name)
	}
	tool.Title = behavior.title
	tool.Annotations = &mcp.ToolAnnotations{
		Title:          behavior.title,
		ReadOnlyHint:   behavior.readOnly,
		IdempotentHint: behavior.idempotent,
		OpenWorldHint:  &closedWorld,
	}
	if behavior.openWorld {
		tool.Annotations.OpenWorldHint = &openWorld
	}
	if !behavior.readOnly {
		tool.Annotations.DestructiveHint = &behavior.destructive
	}
	if !o.allowDir {
		schema, err := jsonschema.For[In](nil)
		if err != nil {
			panic(fmt.Sprintf("the input schema of %s: %v", tool.Name, err))
		}
		delete(schema.Properties, "dir")
		tool.InputSchema = schema
	}
	mcp.AddTool(server, tool, handler)
}

// appendFlag appends flag and value to args as one "--flag=value" argument, unless value is empty.
// One argument keeps a value that starts with "-" from being read as another flag.
func appendFlag(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag+"="+value)
}

// appendPositionals appends "--" and then each value that is not empty. sisyphus reads everything
// after "--" as a positional argument, so free text that starts with "-", for example a Markdown
// list item, is not read as a flag. Call it after every flag.
func appendPositionals(args []string, values ...string) []string {
	args = append(args, "--")
	for _, value := range values {
		if value != "" {
			args = append(args, value)
		}
	}
	return args
}

// appendMetadataFilters appends one --metadata filter for each entry, in key order: key=value, or
// key alone for an empty value, which matches any value.
func appendMetadataFilters(args []string, metadata map[string]string) []string {
	for _, key := range slices.Sorted(maps.Keys(metadata)) {
		if metadata[key] == "" {
			args = append(args, "--metadata="+key)
		} else {
			args = append(args, "--metadata="+key+"="+metadata[key])
		}
	}
	return args
}

// appendBoolFlag appends flag to args if value is true.
func appendBoolFlag(args []string, flag string, value bool) []string {
	if !value {
		return args
	}
	return append(args, flag)
}

// appendMetadataFlags appends one --metadata key=value pair per entry.
func appendMetadataFlags(args []string, metadata map[string]string) []string {
	for key, value := range metadata {
		args = append(args, "--metadata", key+"="+value)
	}
	return args
}

func registerTools(server *mcp.Server, o serverOptions) {
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_new",
		Description: "Create a sisyphus issue from issues/TEMPLATE.md. Give summary, context, criteria, and outOfScope, " +
			"so that one call makes a complete issue; the result warns about each section that keeps the template text. " +
			"For work that is already done, give state closed and message. Use start to claim the new issue at once.",
	}, newHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_update",
		Description: "Change a sisyphus issue's state (and move it between issues/open, issues/in-progress, and issues/closed), or edit its title, priority, effort, tags, owner, approver, bookmark, workspace, or metadata. Leave out state to keep it.",
	}, updateHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_start",
		Description: "Start work on a sisyphus issue: move it to issues/in-progress and claim it, with you as the owner. " +
			"An issue that another owner or another workspace has in progress is refused; select another issue. " +
			"A repeated start by the same owner changes nothing.",
	}, startHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_close",
		Description: "Close a sisyphus issue as completed, and move it to issues/closed. Give message: what was done. " +
			"It fills the Resolution section.",
	}, closeHandler("close"))
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_abandon",
		Description: "Close a sisyphus issue as abandoned: the work will not happen. Give message: why the work " +
			"stopped, and what replaces it. It fills the Resolution section.",
	}, closeHandler("abandon"))
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_show",
		Description: "Show one sisyphus issue: its frontmatter fields and body.",
	}, showHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_list",
		Description: "List and filter sisyphus issues by state, priority, tags, owner, parent, or whether they are blocked by an open dependency. Use ready to find the issues that can start now.",
	}, listHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_search",
		Description: "Search sisyphus issues by frontmatter filters and query words, which can be in any order, over title and body, optionally scoped to one section (for example only the Summary). Each match has the lines that match the query, with their sections; use sisyphus_show to read a whole issue.",
	}, searchHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_graph",
		Description: "Draw a sisyphus issue, everything below it (sub-issues and dependents, all the way down), and the path above it (parents and dependencies, all the way up), with their states, and say how many other linked issues are not drawn. Each directory is a rounded box around its issues, and each issue box shows only the file name, with the state on the line below. The issue itself has a double box. Available issues (not closed, with no open dependency or sub-issue, so ready to start) have a heavy box and available: true in JSON. With full, an issue that is not below the issue or on its path above has a dashed box and indirect: true in JSON. Heavy arrows trace the work path from what the issue waits on down to the available issues to start now, which a \"start now:\" legend line names. With full, draw every linked issue. A drawing of more than maxIssues issues (default 200) is refused: use json or mermaid for a large graph. Arrows point from the issue that comes first: solid from a parent to a sub-issue, dotted from a dependency to the issue that depends on it.",
	}, graphHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_claims",
		Description: "List the issues that each jj workspace or git worktree of the repo has in progress, before " +
			"the work merges. Returns JSON: name, owner, workspace, bookmark, since, and status (here: this " +
			"workspace; active: another workspace; stale: the workspace no longer has the issue in progress). " +
			"A start of an issue that another workspace has claimed fails.",
	}, claimsHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_parent",
		Description: "Set or clear a sisyphus issue's parent (making it a sub-issue of another issue).",
	}, parentHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_remote",
		Description: "Set or clear a sisyphus issue's remote reference: the URL of a GitHub issue or Jira ticket it corresponds to.",
	}, remoteHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_depends_on",
		Description: "Add or remove an issue that a sisyphus issue depends on (must close before it can start).",
	}, dependsOnHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_edit",
		Description: "Replace the text of one section of a sisyphus issue's body, for example Summary or Resolution, " +
			"or append to it, for example a dated line in Notes. Use it to complete the Resolution section when " +
			"an issue closes. An append to a section that holds only the template placeholder replaces the placeholder.",
	}, editHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_rename",
		Description: "Rename a sisyphus issue, or move it to a directory, and change every wikilink to it in the repo. " +
			"Prefer a move to a directory, for example fix-login-bug to web/fix-login-bug: it keeps the file name, which " +
			"commit messages use. Use dryRun to see the changes first.",
	}, renameHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_slug",
		Description: "Make a valid name for a NEW issue from text, for example a title: an ASCII name that no file in the repo has. " +
			"It does not find an existing issue: use sisyphus_search or sisyphus_list for that. sisyphus_new makes the name " +
			"from the title by itself, so you rarely need this tool. " +
			"Letters are spelled in ASCII (é becomes e), other characters separate words, filler words such as " +
			"'the' and 'of' are dropped, the first 6 words stay, and -2, -3, and so on is added if the name is " +
			"taken. Fewer than 2 words is an error.",
	}, slugHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_resolve",
		Description: "Find the file a wikilink points to, anywhere in the repo.",
	}, resolveHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_links",
		Description: "List every wikilink in a document and whether each one resolves.",
	}, linksHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_lint",
		Description: "Check sisyphus issues and wikilinks, and change nothing. Give paths or changedSince to check " +
			"only the issues and files of your work; without them, it checks the whole repo. Returns JSON: " +
			"the number of issues and Markdown files checked, and a list of problems, each with a file, a line " +
			"for a link problem, and the problem. An empty list means no problems. Checks: frontmatter shape " +
			"and values, state matches the directory, one state directory per issue, tags without spaces, " +
			"parent and depends-on issues exist with no cycles, and every wikilink resolves.",
	}, lintHandler)
	addTool(server, o, &mcp.Tool{
		Name: "sisyphus_run_checks",
		Description: "Run the check command of each acceptance criterion of a sisyphus issue, and set each checkbox to the " +
			"result: [x] for exit code 0, [ ] for a failure. A check is a line indented below its criterion: " +
			"\"check: `<command>`\", or \"check: [[#<script-name>]]\" for a script of the Checks section. Without " +
			"execute true, it only lists the checks and runs nothing. check and criterion run only some checks. " +
			"Returns JSON: passed, failed, manual (criteria without a check), manual-criteria (each criterion " +
			"without a check, to evaluate by hand), and each check with its number, " +
			"status (pass, fail, timeout, or not-run), and the end of the output of a failure.",
	}, runChecksHandler)
	addTool(server, o, &mcp.Tool{
		Name:        "sisyphus_init",
		Description: "Set up issue tracking (issues/TEMPLATE.md and the open/in-progress/closed directories) in a repo.",
	}, initHandler)
}

type newArgs struct {
	Dir          string            `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name         string            `json:"name,omitempty" jsonschema:"Usually leave it out: the name is then made from the title. Otherwise 2-6 lowercase kebab-case words, for example fix-login-bug, that no other issue has. A directory before the name only groups files; it is not the parent. Use parent to make a sub-issue."`
	Title        string            `json:"title,omitempty" jsonschema:"The issue title. Defaults to a title made from the name."`
	State        string            `json:"state,omitempty" jsonschema:"open, in-progress, or closed. Defaults to open."`
	Priority     string            `json:"priority,omitempty" jsonschema:"critical, high, medium, or low. Defaults to medium."`
	Effort       string            `json:"effort,omitempty" jsonschema:"small, medium, large, or x-large. Defaults to medium."`
	Resolution   string            `json:"resolution,omitempty" jsonschema:"completed or abandoned. Only valid when state is closed; defaults to completed."`
	Tags         string            `json:"tags,omitempty" jsonschema:"Comma-separated tags, for example bug,scheduler. Built-in: bug, feature; any other tag works too."`
	Bookmark     string            `json:"bookmark,omitempty" jsonschema:"The jj bookmark or git branch of the work on the issue."`
	DeferredFrom string            `json:"deferredFrom,omitempty" jsonschema:"An issue name, wikilink, or bookmark that deferred this work."`
	Parent       string            `json:"parent,omitempty" jsonschema:"The exact name of an existing issue that this new issue is a part of (a sub-issue of), as sisyphus_list returns it."`
	Owner        string            `json:"owner,omitempty" jsonschema:"The person or agent working on the issue. With state in-progress, defaults to SISYPHUS_OWNER in the environment of the server."`
	Approver     string            `json:"approver,omitempty" jsonschema:"The person or agent who accepts the issue when it closes."`
	Workspace    string            `json:"workspace,omitempty" jsonschema:"The jj workspace or git worktree where local work on the issue happens."`
	Remote       string            `json:"remote,omitempty" jsonschema:"A URL: the GitHub issue or Jira ticket that tracks this issue outside the repo."`
	DependsOn    string            `json:"dependsOn,omitempty" jsonschema:"Issues that must close before this one can start, comma-separated, for example fix-login-bug,migrate-database. Each must already exist."`
	Start        bool              `json:"start,omitempty" jsonschema:"Start the issue at once, as sisyphus_start does: the state is in-progress, and the issue is claimed for owner."`
	Summary      string            `json:"summary,omitempty" jsonschema:"The text of the Summary section: what must change and why."`
	Context      string            `json:"context,omitempty" jsonschema:"The text of the Context section: the background that an agent needs to start the work."`
	Criteria     []string          `json:"criteria,omitempty" jsonschema:"The acceptance criteria, one condition for each entry. Each entry becomes an unchecked item. More lines of an entry go below its item, for example a check: line."`
	OutOfScope   string            `json:"outOfScope,omitempty" jsonschema:"The text of the Out of scope section: related work that this issue does not include."`
	Notes        string            `json:"notes,omitempty" jsonschema:"The text of the Notes section."`
	Message      string            `json:"message,omitempty" jsonschema:"With state closed: the text of the Resolution section, what was done or why the work stopped."`
	Body         string            `json:"body,omitempty" jsonschema:"The whole body as Markdown, in place of the template body. It must have at least one ## section of the template. Cannot be used with summary, context, criteria, outOfScope, or notes."`
	Metadata     map[string]string `json:"metadata,omitempty" jsonschema:"Arbitrary key-value notes, for example a session id so work can be resumed with context later."`
	JSON         bool              `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func newHandler(ctx context.Context, _ *mcp.CallToolRequest, in newArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"new"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendFlag(args, "--title", in.Title)
	args = appendFlag(args, "--state", in.State)
	args = appendFlag(args, "--priority", in.Priority)
	args = appendFlag(args, "--effort", in.Effort)
	args = appendFlag(args, "--resolution", in.Resolution)
	args = appendFlag(args, "--tags", in.Tags)
	args = appendFlag(args, "--bookmark", in.Bookmark)
	args = appendFlag(args, "--deferred-from", in.DeferredFrom)
	args = appendFlag(args, "--parent", in.Parent)
	args = appendFlag(args, "--owner", in.Owner)
	args = appendFlag(args, "--approver", in.Approver)
	args = appendFlag(args, "--workspace", in.Workspace)
	args = appendFlag(args, "--remote", in.Remote)
	args = appendFlag(args, "--depends-on", in.DependsOn)
	args = appendBoolFlag(args, "--start", in.Start)
	args = appendFlag(args, "--summary", in.Summary)
	args = appendFlag(args, "--context", in.Context)
	for _, criterion := range in.Criteria {
		args = append(args, "--criteria="+criterion)
	}
	args = appendFlag(args, "--out-of-scope", in.OutOfScope)
	args = appendFlag(args, "--notes", in.Notes)
	args = appendFlag(args, "--message", in.Message)
	if in.Body != "" {
		file, err := os.CreateTemp("", "sisyphus-body-*.md")
		if err != nil {
			return nil, nil, err
		}
		defer os.Remove(file.Name())
		_, err = file.WriteString(in.Body)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, nil, err
		}
		args = appendFlag(args, "--body", file.Name())
	}
	args = appendMetadataFlags(args, in.Metadata)
	args = appendPositionals(args, in.Name)
	return sisyphusResult(ctx, in.Dir, args...)
}

type updateArgs struct {
	Dir        string            `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name       string            `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	State      string            `json:"state,omitempty" jsonschema:"The new state: open, in-progress, or closed. Leave it out to keep the current state and change only the other fields."`
	Resolution string            `json:"resolution,omitempty" jsonschema:"completed or abandoned. Only valid when state is closed; defaults to completed."`
	Bookmark   string            `json:"bookmark,omitempty" jsonschema:"The jj bookmark or git branch of the work. Set it when work starts."`
	Owner      string            `json:"owner,omitempty" jsonschema:"The person or agent working on the issue. When the issue starts, defaults to SISYPHUS_OWNER in the environment of the server."`
	Approver   string            `json:"approver,omitempty" jsonschema:"The person or agent who accepts the issue when it closes."`
	Workspace  string            `json:"workspace,omitempty" jsonschema:"The jj workspace or git worktree where local work on the issue happens. Appended to the issue's workspace history."`
	Priority   string            `json:"priority,omitempty" jsonschema:"Change the priority: critical, high, medium, or low."`
	Effort     string            `json:"effort,omitempty" jsonschema:"Change the effort: small, medium, large, or x-large."`
	Tags       string            `json:"tags,omitempty" jsonschema:"Replace the tags, comma-separated, for example bug,scheduler. Built-in: bug, feature; any other tag works too."`
	Take       bool              `json:"take,omitempty" jsonschema:"Take an issue that is in progress from its owner, with owner as the new owner. Without it, a change of the owner of an issue in progress fails. Only when the old owner has stopped the work."`
	Reopen     bool              `json:"reopen,omitempty" jsonschema:"Reopen an issue whose close was a mistake: with state open or in-progress, move a closed issue back. Only for a mistake; for more work after a real close, create a new issue."`
	AddTags    string            `json:"addTags,omitempty" jsonschema:"Add tags, comma-separated, and keep the others. Cannot be used with tags."`
	RemoveTags string            `json:"removeTags,omitempty" jsonschema:"Remove tags, comma-separated, and keep the others. Cannot be used with tags."`
	Title      string            `json:"title,omitempty" jsonschema:"Change the title. sisyphus changes the title field and the first # heading of the body."`
	Message    string            `json:"message,omitempty" jsonschema:"With state closed: the text of the Resolution section, what was done or why the work stopped."`
	Metadata   map[string]string `json:"metadata,omitempty" jsonschema:"Arbitrary key-value notes to add or update, for example a session id. Merged into the existing notes; never cleared automatically."`
	JSON       bool              `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func updateHandler(ctx context.Context, _ *mcp.CallToolRequest, in updateArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"update"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendFlag(args, "--resolution", in.Resolution)
	args = appendFlag(args, "--bookmark", in.Bookmark)
	args = appendFlag(args, "--owner", in.Owner)
	args = appendFlag(args, "--approver", in.Approver)
	args = appendFlag(args, "--workspace", in.Workspace)
	args = appendFlag(args, "--priority", in.Priority)
	args = appendFlag(args, "--effort", in.Effort)
	args = appendFlag(args, "--tags", in.Tags)
	args = appendBoolFlag(args, "--reopen", in.Reopen)
	args = appendBoolFlag(args, "--take", in.Take)
	args = appendFlag(args, "--add-tags", in.AddTags)
	args = appendFlag(args, "--remove-tags", in.RemoveTags)
	args = appendFlag(args, "--title", in.Title)
	args = appendFlag(args, "--message", in.Message)
	args = appendMetadataFlags(args, in.Metadata)
	args = appendPositionals(args, in.Name, in.State)
	return sisyphusResult(ctx, in.Dir, args...)
}

type startArgs struct {
	Dir       string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name      string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	Owner     string `json:"owner,omitempty" jsonschema:"Your name as the owner of the issue. Defaults to SISYPHUS_OWNER in the environment of the server."`
	Bookmark  string `json:"bookmark,omitempty" jsonschema:"The jj bookmark or git branch of the work."`
	Workspace string `json:"workspace,omitempty" jsonschema:"The jj workspace or git worktree where the work happens. Appended to the issue's workspace history."`
	Take      bool   `json:"take,omitempty" jsonschema:"Take the issue from the owner or workspace that has it in progress. Only when a human tells you that the old owner has stopped the work."`
	JSON      bool   `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func startHandler(ctx context.Context, _ *mcp.CallToolRequest, in startArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"start"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendFlag(args, "--owner", in.Owner)
	args = appendFlag(args, "--bookmark", in.Bookmark)
	args = appendFlag(args, "--workspace", in.Workspace)
	args = appendBoolFlag(args, "--take", in.Take)
	args = appendPositionals(args, in.Name)
	return sisyphusResult(ctx, in.Dir, args...)
}

type closeArgs struct {
	Dir     string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name    string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	Message string `json:"message" jsonschema:"The text of the Resolution section, as Markdown. For a close: what was done. For an abandon: why the work stopped, and what replaces it."`
	JSON    bool   `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

// closeHandler returns the handler of sisyphus_close or sisyphus_abandon, which run the command of
// the same name. Both need a message, so that the Resolution section tells what happened.
func closeHandler(command string) func(context.Context, *mcp.CallToolRequest, closeArgs) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in closeArgs) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Message) == "" {
			return nil, nil, fmt.Errorf("Give message: the text of the Resolution section. For sisyphus_%s, tell %s.", command, map[string]string{
				"close":   "what was done",
				"abandon": "why the work stopped, and what replaces it",
			}[command])
		}
		args := []string{command}
		args = appendBoolFlag(args, "--json", in.JSON)
		args = appendFlag(args, "--message", in.Message)
		args = appendPositionals(args, in.Name)
		return sisyphusResult(ctx, in.Dir, args...)
	}
}

type showArgs struct {
	Dir  string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	Text bool   `json:"text,omitempty" jsonschema:"Return the human-readable text form instead of JSON."`
	All  bool   `json:"all,omitempty" jsonschema:"Keep the sections that hold only template text in the body, as the file has them."`
}

func showHandler(ctx context.Context, _ *mcp.CallToolRequest, in showArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"show"}
	args = appendBoolFlag(args, "--json", !in.Text)
	args = appendBoolFlag(args, "--all", in.All)
	args = appendPositionals(args, in.Name)
	return sisyphusResult(ctx, in.Dir, args...)
}

type listArgs struct {
	Dir      string            `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	State    string            `json:"state,omitempty" jsonschema:"Comma-separated states to include: open, in-progress, closed, or all. Defaults to open and in-progress."`
	Priority string            `json:"priority,omitempty" jsonschema:"Comma-separated priorities to include: critical, high, medium, low."`
	Tags     string            `json:"tags,omitempty" jsonschema:"Comma-separated tags, for example bug; matches an issue with any of them. Built-in: bug, feature."`
	Owner    string            `json:"owner,omitempty" jsonschema:"Only issues with exactly this owner."`
	Mine     bool              `json:"mine,omitempty" jsonschema:"Only issues whose owner is the value of SISYPHUS_OWNER in the environment of the server. Cannot be used with owner."`
	Metadata map[string]string `json:"metadata,omitempty" jsonschema:"Only issues whose metadata has every key with its value, for example {\"delegate\": \"merge-queue\"}. An empty value matches any value of the key."`
	Parent   string            `json:"parent,omitempty" jsonschema:"Only direct sub-issues of this issue."`
	Blocked  bool              `json:"blocked,omitempty" jsonschema:"Only issues with a depends-on issue that is not yet closed."`
	Ready    bool              `json:"ready,omitempty" jsonschema:"Only issues that can start now: not closed, with no depends-on issue and no sub-issue that is not closed. Cannot be used with blocked."`
	Text     bool              `json:"text,omitempty" jsonschema:"Return the human-readable table instead of JSON."`
	Limit    int               `json:"limit,omitempty" jsonschema:"Return at most this many issues. A warning tells how many were left out."`
}

func listHandler(ctx context.Context, _ *mcp.CallToolRequest, in listArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"list"}
	args = appendFlag(args, "--state", in.State)
	args = appendFlag(args, "--priority", in.Priority)
	args = appendFlag(args, "--tags", in.Tags)
	args = appendFlag(args, "--owner", in.Owner)
	args = appendBoolFlag(args, "--mine", in.Mine)
	args = appendMetadataFilters(args, in.Metadata)
	args = appendFlag(args, "--parent", in.Parent)
	args = appendBoolFlag(args, "--blocked", in.Blocked)
	args = appendBoolFlag(args, "--ready", in.Ready)
	if in.Limit > 0 {
		args = appendFlag(args, "--limit", strconv.Itoa(in.Limit))
	}
	args = appendBoolFlag(args, "--json", !in.Text)
	return sisyphusResult(ctx, in.Dir, args...)
}

type searchArgs struct {
	Dir      string            `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Query    string            `json:"query,omitempty" jsonschema:"Words that the title and body must all have, in any order, without regard to case, for example docs site theme. Put words in double quotes to match an exact phrase. Optional: filters alone also work."`
	State    string            `json:"state,omitempty" jsonschema:"Comma-separated states to include: open, in-progress, closed, or all. Defaults to open and in-progress."`
	Priority string            `json:"priority,omitempty" jsonschema:"Comma-separated priorities to include: critical, high, medium, low."`
	Tags     string            `json:"tags,omitempty" jsonschema:"Comma-separated tags, for example bug; matches an issue with any of them. Built-in: bug, feature."`
	Owner    string            `json:"owner,omitempty" jsonschema:"Only issues with exactly this owner."`
	Mine     bool              `json:"mine,omitempty" jsonschema:"Only issues whose owner is the value of SISYPHUS_OWNER in the environment of the server. Cannot be used with owner."`
	Metadata map[string]string `json:"metadata,omitempty" jsonschema:"Only issues whose metadata has every key with its value, for example {\"delegate\": \"merge-queue\"}. An empty value matches any value of the key."`
	Parent   string            `json:"parent,omitempty" jsonschema:"Only direct sub-issues of this issue."`
	Blocked  bool              `json:"blocked,omitempty" jsonschema:"Only issues with a depends-on issue that is not yet closed."`
	Ready    bool              `json:"ready,omitempty" jsonschema:"Only issues that can start now: not closed, with no depends-on issue and no sub-issue that is not closed. Cannot be used with blocked."`
	Section  string            `json:"section,omitempty" jsonschema:"Restrict the query and the returned content to one section, for example summary."`
	Content  bool              `json:"content,omitempty" jsonschema:"Return the whole body of each match instead of only the matched lines."`
	Limit    int               `json:"limit,omitempty" jsonschema:"Return at most this many issues. A warning tells how many were left out."`
	Text     bool              `json:"text,omitempty" jsonschema:"Return human-readable text instead of JSON."`
}

func searchHandler(ctx context.Context, _ *mcp.CallToolRequest, in searchArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"search"}
	args = appendFlag(args, "--state", in.State)
	args = appendFlag(args, "--priority", in.Priority)
	args = appendFlag(args, "--tags", in.Tags)
	args = appendFlag(args, "--owner", in.Owner)
	args = appendBoolFlag(args, "--mine", in.Mine)
	args = appendMetadataFilters(args, in.Metadata)
	args = appendFlag(args, "--parent", in.Parent)
	args = appendBoolFlag(args, "--blocked", in.Blocked)
	args = appendBoolFlag(args, "--ready", in.Ready)
	args = appendFlag(args, "--section", in.Section)
	args = appendBoolFlag(args, "--content", in.Content)
	if in.Limit > 0 {
		args = appendFlag(args, "--limit", strconv.Itoa(in.Limit))
	}
	args = appendBoolFlag(args, "--json", !in.Text)
	args = appendPositionals(args, in.Query)
	return sisyphusResult(ctx, in.Dir, args...)
}

type graphArgs struct {
	Dir       string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name      string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	JSON      bool   `json:"json,omitempty" jsonschema:"Return the nodes and edges as JSON instead of a drawing."`
	Mermaid   bool   `json:"mermaid,omitempty" jsonschema:"Return Mermaid flowchart source instead of a drawing."`
	Full      bool   `json:"full,omitempty" jsonschema:"Draw every linked issue, not only what is below this issue and the path above it."`
	State     string `json:"state,omitempty" jsonschema:"Draw only the issues in these states, comma-separated, for example open,in-progress for the work that remains. The issue itself is always drawn."`
	MaxIssues int    `json:"maxIssues,omitempty" jsonschema:"Do not draw more issues than this (default 200); use json or mermaid for a larger graph."`
}

func graphHandler(ctx context.Context, _ *mcp.CallToolRequest, in graphArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"graph"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendBoolFlag(args, "--mermaid", in.Mermaid)
	args = appendBoolFlag(args, "--full", in.Full)
	args = appendFlag(args, "--state", in.State)
	if in.MaxIssues > 0 {
		args = appendFlag(args, "--max-issues", strconv.Itoa(in.MaxIssues))
	}
	args = appendPositionals(args, in.Name)
	return sisyphusResult(ctx, in.Dir, args...)
}

type claimsArgs struct {
	Dir   string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Prune bool   `json:"prune,omitempty" jsonschema:"Remove the stale claims, and list the others."`
}

func claimsHandler(ctx context.Context, _ *mcp.CallToolRequest, in claimsArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"claims", "--json"}
	args = appendBoolFlag(args, "--prune", in.Prune)
	return sisyphusResult(ctx, in.Dir, args...)
}

type parentArgs struct {
	Dir    string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name   string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	Parent string `json:"parent,omitempty" jsonschema:"The parent issue to set. Omit and set clear to remove the current parent instead."`
	Clear  bool   `json:"clear,omitempty" jsonschema:"Remove the issue's current parent instead of setting a new one."`
	JSON   bool   `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func parentHandler(ctx context.Context, _ *mcp.CallToolRequest, in parentArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"parent"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendBoolFlag(args, "--clear", in.Clear)
	args = appendPositionals(args, in.Name, in.Parent)
	return sisyphusResult(ctx, in.Dir, args...)
}

type remoteArgs struct {
	Dir   string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name  string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	URL   string `json:"url,omitempty" jsonschema:"The GitHub issue or Jira ticket URL to set. Omit and set clear to remove the current one instead."`
	Clear bool   `json:"clear,omitempty" jsonschema:"Remove the issue's current remote reference instead of setting a new one."`
	JSON  bool   `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func remoteHandler(ctx context.Context, _ *mcp.CallToolRequest, in remoteArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"remote"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendBoolFlag(args, "--clear", in.Clear)
	args = appendPositionals(args, in.Name, in.URL)
	return sisyphusResult(ctx, in.Dir, args...)
}

type dependsOnArgs struct {
	Dir           string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name          string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	BlockingIssue string `json:"blockingIssue,omitempty" jsonschema:"The issue that must close first, to add or (with clear) remove. Omit with clear to remove every dependency."`
	Clear         bool   `json:"clear,omitempty" jsonschema:"Remove blockingIssue (if given) or every dependency (if not) instead of adding one."`
	JSON          bool   `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func dependsOnHandler(ctx context.Context, _ *mcp.CallToolRequest, in dependsOnArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"depends-on"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendBoolFlag(args, "--clear", in.Clear)
	args = appendPositionals(args, in.Name, in.BlockingIssue)
	return sisyphusResult(ctx, in.Dir, args...)
}

type editArgs struct {
	Dir     string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name    string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	Section string `json:"section" jsonschema:"The heading of the section, matched case-insensitively, for example resolution, summary, or notes."`
	Text    string `json:"text" jsonschema:"The new text of the section, as Markdown. It can have more than one line."`
	Append  bool   `json:"append,omitempty" jsonschema:"Add the text at the end of the section, after a blank line, instead of replacing the section."`
	JSON    bool   `json:"json,omitempty" jsonschema:"Return the changed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func editHandler(ctx context.Context, _ *mcp.CallToolRequest, in editArgs) (*mcp.CallToolResult, any, error) {
	// sisyphus edit with only a name opens an editor, which an MCP server cannot use.
	if strings.TrimSpace(in.Section) == "" {
		return nil, nil, errors.New("Give section: the heading of the section to change, for example notes, summary, or resolution.")
	}
	args := []string{"edit"}
	args = appendBoolFlag(args, "--json", in.JSON)
	args = appendBoolFlag(args, "--append", in.Append)
	// The text goes even when it is empty, so that sisyphus tells that the text is empty.
	// appendPositionals drops an empty value, and edit with two arguments gives a less clear error.
	args = append(appendPositionals(args, in.Name, in.Section), in.Text)
	return sisyphusResult(ctx, in.Dir, args...)
}

type renameArgs struct {
	Dir     string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name    string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	NewName string `json:"newName" jsonschema:"The new full name: 2-6 lowercase kebab-case words, optionally below kebab-case directories, for example web/fix-login-bug."`
	DryRun  bool   `json:"dryRun,omitempty" jsonschema:"Return the move and each link that would change, as JSON, and change nothing."`
	JSON    bool   `json:"json,omitempty" jsonschema:"Return the renamed issue as JSON (as sisyphus_show returns it) with its path and the warnings, instead of the path."`
}

func renameHandler(ctx context.Context, _ *mcp.CallToolRequest, in renameArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"rename"}
	args = appendBoolFlag(args, "--json", in.JSON || in.DryRun)
	args = appendBoolFlag(args, "--dry-run", in.DryRun)
	args = appendPositionals(args, in.Name, in.NewName)
	return sisyphusResult(ctx, in.Dir, args...)
}

type slugArgs struct {
	Dir  string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Text string `json:"text" jsonschema:"Arbitrary text, for example a title, to turn into a unique issue name."`
}

func slugHandler(ctx context.Context, _ *mcp.CallToolRequest, in slugArgs) (*mcp.CallToolResult, any, error) {
	return sisyphusResult(ctx, in.Dir, appendPositionals([]string{"slug"}, in.Text)...)
}

type resolveArgs struct {
	Dir      string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Link     string `json:"link" jsonschema:"A wikilink, issue name, or path to resolve, for example [[some-doc]]."`
	All      bool   `json:"all,omitempty" jsonschema:"Print every match. Without this, an ambiguous link is an error."`
	Absolute bool   `json:"absolute,omitempty" jsonschema:"Print absolute paths instead of paths from the repo root."`
}

func resolveHandler(ctx context.Context, _ *mcp.CallToolRequest, in resolveArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"resolve"}
	args = appendBoolFlag(args, "--all", in.All)
	args = appendBoolFlag(args, "--absolute", in.Absolute)
	args = appendPositionals(args, in.Link)
	return sisyphusResult(ctx, in.Dir, args...)
}

type linksArgs struct {
	Dir      string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Document string `json:"document" jsonschema:"The path of the Markdown file to check."`
	Absolute bool   `json:"absolute,omitempty" jsonschema:"Report absolute paths instead of paths from the repo root."`
}

func linksHandler(ctx context.Context, _ *mcp.CallToolRequest, in linksArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"links", "--json"}
	args = appendBoolFlag(args, "--absolute", in.Absolute)
	args = appendPositionals(args, in.Document)
	return sisyphusResult(ctx, in.Dir, args...)
}

type lintArgs struct {
	Dir          string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Paths        string `json:"paths,omitempty" jsonschema:"Check only these, comma-separated: issue names, Markdown files, or directories, for example fix-login-bug,design/notes.md."`
	ChangedSince string `json:"changedSince,omitempty" jsonschema:"Check only the Markdown files that changed since this jj or git revision, with the working copy, for example main."`
}

func lintHandler(ctx context.Context, _ *mcp.CallToolRequest, in lintArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"lint", "--json"}
	args = appendFlag(args, "--changed-since", in.ChangedSince)
	var paths []string
	for _, path := range strings.Split(in.Paths, ",") {
		paths = append(paths, strings.TrimSpace(path))
	}
	args = appendPositionals(args, paths...)
	out, err := runSisyphusReport(ctx, in.Dir, args...)
	if err != nil {
		return nil, nil, err
	}
	return withStructuredContent(textResult(out))
}

type initArgs struct {
	Dir    string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Force  bool   `json:"force,omitempty" jsonschema:"Replace issues/TEMPLATE.md if it already exists."`
	Nested bool   `json:"nested,omitempty" jsonschema:"Make a tracker below a directory that already has one. Without it, that is an error."`
}

func initHandler(ctx context.Context, _ *mcp.CallToolRequest, in initArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"init"}
	args = appendBoolFlag(args, "--force", in.Force)
	args = appendBoolFlag(args, "--nested", in.Nested)
	return sisyphusResult(ctx, in.Dir, args...)
}

type runChecksArgs struct {
	Dir       string `json:"dir,omitempty" jsonschema:"Leave this out. Only to act on another repo than the one of the server: the absolute path of a directory in that repo."`
	Name      string `json:"name" jsonschema:"The exact name of an existing issue, as sisyphus_list or sisyphus_search returns it, for example fix-login-bug. Do not guess a name: search for the issue first."`
	Execute   bool   `json:"execute,omitempty" jsonschema:"Run the checks. Without it, the tool only lists them. Read the commands first in an issue that you did not write."`
	CheckDir  string `json:"checkDir,omitempty" jsonschema:"The absolute path of the directory to run the checks in, for example your workspace. Default: the check-dir metadata of the issue, else the repo root."`
	DryRun    bool   `json:"dryRun,omitempty" jsonschema:"Run the checks and change no checkbox."`
	Timeout   string `json:"timeout,omitempty" jsonschema:"The time limit of one check, as a Go duration such as 10m. Default: 5m."`
	Check     string `json:"check,omitempty" jsonschema:"Run only these scripts of the Checks section, comma-separated names, for example claims-survive-restart."`
	Criterion string `json:"criterion,omitempty" jsonschema:"Run only the checks of these criteria, comma-separated numbers from 1, as the list shows them, for example 2,5."`
	Verbose   bool   `json:"verbose,omitempty" jsonschema:"Without execute, also return the code of each script, to read it before you run it."`
}

// runChecksLimit is the time limit of one call of sisyphus_run_checks, for all of its checks.
const runChecksLimit = time.Hour

func runChecksHandler(ctx context.Context, _ *mcp.CallToolRequest, in runChecksArgs) (*mcp.CallToolResult, any, error) {
	args := []string{"run-checks", "--json"}
	args = appendBoolFlag(args, "--list", !in.Execute)
	args = appendBoolFlag(args, "--dry-run", in.Execute && in.DryRun)
	args = appendFlag(args, "--dir", in.CheckDir)
	args = appendFlag(args, "--timeout", in.Timeout)
	args = appendFlag(args, "--check", in.Check)
	args = appendFlag(args, "--criterion", in.Criterion)
	args = appendBoolFlag(args, "--verbose", in.Verbose && !in.Execute)
	args = appendPositionals(args, in.Name)
	out, err := reportOf(execSisyphusWithin(ctx, max(timeout(), runChecksLimit), true, in.Dir, args...))
	if err != nil {
		return nil, nil, err
	}
	return withStructuredContent(textResult(out))
}
