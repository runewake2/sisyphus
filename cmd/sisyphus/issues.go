package main

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/runewake2/sisyphus/internal/checks"
	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/issues"
	"github.com/runewake2/sisyphus/internal/markdown"
	"golang.org/x/text/unicode/norm"
)

var (
	// builtinTags are suggested in the template and in --help. Tags stay free-form: these are not enforced.
	builtinTags = []string{"bug", "feature"}
)

const (
	openWorkFieldsError = "An open issue has no owner and no bookmark: nobody works on it yet. Leave out --owner and --bookmark, or give the state in-progress."
	stateDirectoryList  = "issues/open, issues/in-progress, or issues/closed"
	noBookmarkWarning   = "The issue is in-progress but has no bookmark. Set it with --bookmark."
	// ownerVariable names the environment variable that gives the owner of an issue that starts, when
	// --owner is not given. An agent harness sets it once for each agent.
	ownerVariable = "SISYPHUS_OWNER"
)

// environmentOwner returns the value of SISYPHUS_OWNER, or "" when it is not set.
func environmentOwner() string {
	return strings.TrimSpace(os.Getenv(ownerVariable))
}

// noOwnerWarning is the warning for an issue that starts with no owner.
func noOwnerWarning(name string) string {
	return fmt.Sprintf("Issue '%s' is in progress with no owner, so nobody can tell who works on it. Give --owner, or set %s.", name, ownerVariable)
}

// newOptions holds the values of "sisyphus new". An empty resolution and a nil pointer mean that the option was not given.
type newOptions struct {
	name, state, resolution, priority, effort, tags string
	title, bookmark, deferredFrom, parent           *string
	owner, approver, workspace                      *string
	remote, context                                 *string
	summary, outOfScope, notes, message, body       *string
	criteria, dependsOn                             []string
	metadata                                        map[string]string
}

// newSections are the sections of the template that a flag of new fills, in the order of the template.
var newSections = []struct{ flag, heading string }{
	{"--summary", "Summary"},
	{"--context", "Context"},
	{"--out-of-scope", "Out of scope"},
	{"--notes", "Notes"},
}

// requiredSections are the sections that an issue needs before work can start. new warns when one
// of them still holds the template text.
var requiredSections = []struct{ flag, heading string }{
	{"--summary", "Summary"},
	{"--context", "Context"},
	{"--criteria", "Acceptance criteria"},
}

// warnOpenDependencies warns when an issue is in progress while some of its depends-on issues are
// not closed. depends-on means "must close before this one can start". It is a warning, not an
// error, because a person may start blocked work on purpose.
func warnOpenDependencies(x *issues.Index, name string, doc *issuefile.Document, warnings io.Writer) {
	if open := issues.OpenDependencies(x, doc); len(open) > 0 {
		warn(warnings, fmt.Sprintf("Issue '%s' is in progress, but it depends on issues that are not closed: %s.", name, strings.Join(open, ", ")))
	}
}

// checkOpenWorkFields fails when an open issue would get an owner or a bookmark. Those fields
// describe active work, so sisyphus clears them for an open issue; a value that the user gave must
// not be dropped without a message.
func checkOpenWorkFields(state string, owner, bookmark *string) error {
	if state == "open" && (valueOrEmpty(owner) != "" || valueOrEmpty(bookmark) != "") {
		return errors.New(openWorkFieldsError)
	}
	return nil
}

// setTitleHeading sets the first "# " heading of the body, outside code blocks, to title. A body
// with no such heading does not change.
func setTitleHeading(doc *issuefile.Document, title string) {
	for _, index := range markdown.OutsideCodeFences(doc.Body) {
		if markdown.HeadingPattern.MatchString(doc.Body[index]) && markdown.HeadingLevel(doc.Body[index]) == 1 {
			doc.Body[index] = "# " + title
			return
		}
	}
}

// validateTitle rejects a title that the frontmatter, the "# Title" heading, and the list table
// cannot show on one line: an empty title, or one with a line break, a tab, or another control
// character.
func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("The title is empty. Give a title, or leave out --title to make one from the name.")
	}
	if i := strings.IndexFunc(title, unicode.IsControl); i >= 0 {
		return fmt.Errorf("The title has a line break, a tab, or another control character (%q). Give the title on one line.", title[i:i+1])
	}
	return nil
}

// baseName is the last part of a full issue name, which is also its file name without ".md".
func baseName(name string) string {
	return name[strings.LastIndex(name, "/")+1:]
}

// withoutFieldComment removes the inline comment of a frontmatter field line, because the template
// documents the fields and an issue must not repeat that documentation.
func withoutFieldComment(line string) string {
	f, ok := issuefile.ParseField(line)
	if !ok || f.Comment == "" {
		return line
	}
	return strings.TrimRight(strings.TrimSuffix(line, f.Comment), " \t")
}

func newIssue(root string, o newOptions, warnings io.Writer) (string, error) {
	x := newIndex(root)
	if o.name == "" && o.title != nil {
		// Without a name, make it from the title, as sisyphus slug does.
		name, err := uniqueSlug(root, *o.title)
		if err != nil {
			return "", err
		}
		o.name = name
	}
	if !issues.ValidName(o.name) {
		message := fmt.Sprintf("Invalid issue name '%s'. Use 2-6 lowercase words in kebab-case, for example fix-login-bug, optionally below kebab-case directories, for example web/auth/fix-login-bug.", o.name)
		if suggestion, err := uniqueSlug(root, o.name); err == nil && o.title == nil {
			message += fmt.Sprintf(" To use it as the title, run: sisyphus new %s --title %s", suggestion, issuefile.Quote(o.name))
		}
		return "", errors.New(message)
	}
	resolution := resolveResolution(o.state, o.resolution)
	if err := checkResolution(o.state, resolution, "Set --resolution only when the state is closed."); err != nil {
		return "", err
	}
	if err := validateTags(o.tags); err != nil {
		return "", err
	}
	if err := checkOpenWorkFields(o.state, o.owner, o.bookmark); err != nil {
		return "", err
	}
	if o.state == "in-progress" && o.owner == nil {
		if owner := environmentOwner(); owner != "" {
			o.owner = &owner
		}
	}

	if existing := x.Exact(o.name); len(existing) > 0 {
		return "", fmt.Errorf("Issue '%s' already exists: %s.", o.name, relative(root, existing[0].Path))
	}
	if clashes := nameClashes(root, baseName(o.name)); len(clashes) > 0 {
		advice := fmt.Sprintf("Link to the full name, [[%s]].", o.name)
		if o.name == baseName(o.name) {
			advice = "Put the issue in a subdirectory to give it a unique full name."
		}
		warn(warnings, fmt.Sprintf("Other files also have the name '%s': %s. A link to [[%s]] is ambiguous. %s",
			baseName(o.name), strings.Join(clashes, ", "), baseName(o.name), advice))
	}

	parentValue := ""
	if o.parent != nil {
		value, err := parentValueFor(x, *o.parent, o.name, warnings)
		if err != nil {
			return "", err
		}
		parentValue = value
	}
	var dependsOnValue []string
	for _, reference := range o.dependsOn {
		if strings.TrimSpace(reference) == "" {
			continue
		}
		value, err := dependsOnValueFor(x, strings.TrimSpace(reference), o.name, warnings)
		if err != nil {
			return "", err
		}
		if !slices.Contains(dependsOnValue, value) {
			dependsOnValue = append(dependsOnValue, value)
		}
	}

	doc, err := loadDocument(filepath.Join(root, "issues", "TEMPLATE.md"))
	if err != nil {
		return "", err
	}
	doc.Front = slices.DeleteFunc(doc.Front, func(line string) bool {
		return strings.HasPrefix(strings.TrimSpace(line), "#")
	})
	for i, line := range doc.Front {
		doc.Front[i] = withoutFieldComment(line)
	}

	title := capitalize(strings.ReplaceAll(baseName(o.name), "-", " "))
	if o.title != nil {
		if err := validateTitle(*o.title); err != nil {
			return "", err
		}
		title = *o.title
	}
	deferred := ""
	if o.deferredFrom != nil {
		value, err := deferredValue(x, *o.deferredFrom, warnings)
		if err != nil {
			return "", err
		}
		deferred = value
	}
	remoteField := ""
	if o.remote != nil {
		value, err := remoteValue(*o.remote)
		if err != nil {
			return "", err
		}
		remoteField = value
	}

	doc.Set("title", issuefile.Quote(title))
	applyState(doc, o.state, resolution)
	doc.Set("priority", o.priority)
	doc.Set("effort", o.effort)
	doc.Set("tags", formatTags(o.tags))
	doc.Set("created", today())
	doc.Set("owner", valueOrEmpty(o.owner))
	doc.Set("approver", valueOrEmpty(o.approver))
	doc.Set("bookmark", valueOrEmpty(o.bookmark))
	if o.workspace != nil {
		addToList(doc, "workspaces", *o.workspace)
	}
	if len(o.metadata) > 0 {
		doc.Set("metadata", issuefile.FormatMetadata(o.metadata))
	}
	doc.Set("deferred-from", deferred)
	doc.Set("parent", parentValue)
	doc.Set("remote", remoteField)
	if len(dependsOnValue) > 0 {
		doc.Set("depends-on", issues.FormatDependsOn(dependsOnValue))
	}
	for i, line := range doc.Body {
		if line == "# <Title>" {
			doc.Body[i] = "# " + title
		}
	}
	if err := fillBody(doc, o, title, resolution); err != nil {
		return "", err
	}
	if strings.TrimSpace(o.tags) == "" {
		warn(warnings, fmt.Sprintf("Issue '%s' has no tags. Give --tags, for example --tags %s.", o.name, strings.Join(builtinTags, " or --tags ")))
	}
	warnTemplateSections(doc, o.name, warnings)

	claims := openClaims(root)
	if o.state == "in-progress" {
		if err := checkClaims(claims, o.name, false, warnings); err != nil {
			return "", err
		}
	}
	destination := issues.FilePath(root, o.state, o.name)
	if err := saveIssue(root, doc, destination, destination); err != nil {
		return "", err
	}
	if o.state == "in-progress" {
		if err := recordClaim(claims, o.name, doc.Get("owner"), doc.Get("bookmark")); err != nil {
			return "", err
		}
	}
	if o.state == "in-progress" && o.bookmark == nil && usesJJ(root) {
		warn(warnings, noBookmarkWarning)
	}
	if o.state == "in-progress" {
		warnOpenDependencies(x, o.name, doc, warnings)
	}
	if o.state == "in-progress" && doc.Get("owner") == "" {
		warn(warnings, noOwnerWarning(o.name))
	}
	return relative(root, destination), nil
}

// updateOptions holds the values of "sisyphus update" that are not positional arguments. A nil pointer means the
// flag was not given. owner and bookmark describe the current, active work on the issue: they are cleared when
// the issue returns to open. workspaces is a history of every workspace that has worked on the issue, so an
// entry is appended, never cleared. approver is not tied to active work and is only ever set explicitly.
// metadata entries are merged into the existing map (added, or overwritten by key), never cleared automatically:
// it is a place for an agent to leave arbitrary notes, such as a session id, so work can be resumed with
// context later, including after the issue closes or reopens.
type updateOptions struct {
	resolution                           string
	bookmark, owner, approver, workspace *string
	priority, effort, tags, title        *string
	addTags, removeTags                  string
	reopen                               bool
	// start is true for sisyphus start: a claim of the issue, also when it is already in progress.
	// take lets the claim replace the owner of an issue that another owner has.
	start, take bool
	// message is the text for the Resolution section, for an issue that closes.
	message  *string
	metadata map[string]string
}

// updateIssue changes the issue that reference gives. An empty state keeps the current state.
func updateIssue(root, reference, state string, o updateOptions, warnings io.Writer) (string, error) {
	x := newIndex(root)
	name, current, doc, err := loadIssue(x, reference)
	if err != nil {
		return "", err
	}
	if state == "" {
		state = current.State
	}
	if o.reopen && (current.State != "closed" || state == "closed") {
		return "", fmt.Errorf("--reopen moves a closed issue back to open or in-progress. Issue '%s' is %s.", name, current.State)
	}
	if current.State == "closed" && state != "closed" && !o.reopen {
		return "", fmt.Errorf("Issue '%s' is closed, and a closed issue stays closed. For more work, create a new issue and link to [[%s]]. If the close was a mistake, reopen it with: sisyphus update %s %s --reopen", name, name, name, state)
	}
	if o.reopen {
		note := fmt.Sprintf("%s: reopened with sisyphus update --reopen, because the close (resolution: %s, closed: %s) was a mistake.", today(), doc.Get("resolution"), doc.Get("closed"))
		appendToSection(doc, "Notes", note)
	}
	resolution := resolveResolution(state, o.resolution)
	if err := checkResolution(state, resolution, "Set --resolution only when the new state is closed."); err != nil {
		return "", err
	}
	if err := checkOpenWorkFields(state, o.owner, o.bookmark); err != nil {
		return "", err
	}
	starts := state == "in-progress" && current.State != "in-progress"
	if (starts || o.start) && o.owner == nil {
		if owner := environmentOwner(); owner != "" {
			o.owner = &owner
		}
	}
	if err := checkClaim(name, current.State, state, doc.Get("owner"), o, warnings); err != nil {
		return "", err
	}
	// A claim also tells the other workspaces of the repo (see claimStore).
	claims := openClaims(root)
	claiming := state == "in-progress" && (starts || o.start || o.owner != nil)
	if claiming {
		if err := checkClaims(claims, name, o.take, warnings); err != nil {
			return "", err
		}
	}
	if recorded := doc.Get("state"); recorded != current.State {
		warn(warnings, fmt.Sprintf("The issue was in issues/%s/ but its state field was '%s'. The update corrects both.", current.State, recorded))
	}

	// When the state does not change and no --resolution is given, the resolution and the closed
	// date stay: applyState would reset an abandoned issue to completed, and its closed date to today.
	if keep := state == current.State && o.resolution == "" && doc.Get("state") == state; !keep {
		applyState(doc, state, resolution)
	}
	if state == "open" {
		doc.Set("bookmark", "")
		doc.Set("owner", "")
	} else {
		if o.bookmark != nil {
			doc.Set("bookmark", *o.bookmark)
		}
		if o.owner != nil {
			doc.Set("owner", *o.owner)
		}
	}
	if len(o.metadata) > 0 {
		merged := issuefile.ParseMetadata(doc.Get("metadata"))
		for k, v := range o.metadata {
			merged[k] = v
		}
		doc.Set("metadata", issuefile.FormatMetadata(merged))
	}
	if o.workspace != nil {
		addToList(doc, "workspaces", *o.workspace)
	}
	if o.approver != nil {
		doc.Set("approver", *o.approver)
	}
	if o.priority != nil {
		if err := oneOf("priority", *o.priority, issues.Priorities); err != nil {
			return "", err
		}
		doc.Set("priority", *o.priority)
	}
	if o.effort != nil {
		if err := oneOf("effort", *o.effort, issues.Efforts); err != nil {
			return "", err
		}
		doc.Set("effort", *o.effort)
	}
	if o.tags != nil {
		if err := validateTags(*o.tags); err != nil {
			return "", err
		}
		doc.Set("tags", formatTags(*o.tags))
	}
	if o.addTags != "" || o.removeTags != "" {
		if err := validateTags(o.addTags); err != nil {
			return "", err
		}
		tags := issuefile.ParseList(doc.Get("tags"))
		for _, tag := range issuefile.ParseList(formatTags(o.addTags)) {
			if !containsFold(tags, tag) {
				tags = append(tags, tag)
			}
		}
		removed := issuefile.ParseList(o.removeTags)
		tags = slices.DeleteFunc(tags, func(tag string) bool { return containsFold(removed, tag) })
		doc.Set("tags", issuefile.FormatList(tags))
	}
	if o.title != nil {
		if err := validateTitle(*o.title); err != nil {
			return "", err
		}
		doc.Set("title", issuefile.Quote(*o.title))
		setTitleHeading(doc, *o.title)
	}
	if state == "in-progress" && doc.Get("bookmark") == "" && usesJJ(root) {
		warn(warnings, noBookmarkWarning)
	}
	if state == "in-progress" {
		warnOpenDependencies(x, name, doc, warnings)
	}
	if starts && doc.Get("owner") == "" {
		warn(warnings, noOwnerWarning(name))
	}
	if o.message != nil {
		if state != "closed" {
			return "", errors.New("--message is the text of the Resolution section, so it needs the state closed.")
		}
		if err := setSection(doc, name, "Resolution", *o.message, false); err != nil {
			return "", err
		}
	}
	if state == "closed" && current.State != "closed" {
		var open []string
		for _, sub := range subIssues(x, name) {
			if sub.state != "closed" {
				open = append(open, sub.name)
			}
		}
		if len(open) > 0 {
			warn(warnings, fmt.Sprintf("Issue '%s' has sub-issues that are not closed: %s.", name, strings.Join(open, ", ")))
		}
		var blocked []string
		for _, dep := range dependents(x, name) {
			if dep.state != "closed" {
				blocked = append(blocked, dep.name)
			}
		}
		if len(blocked) > 0 {
			warn(warnings, fmt.Sprintf("Issue '%s' is closing, but these issues still depend on it: %s.", name, strings.Join(blocked, ", ")))
		}
		if section, ok := markdown.Section(doc.Body, "Resolution"); ok && isPlaceholder(section) {
			warn(warnings, fmt.Sprintf("The Resolution section of '%s' holds no text. Complete it with: sisyphus edit %s resolution \"<text>\"", name, name))
		}
		if resolution == "completed" {
			warnUnmetCriteria(doc.Body, name, warnings)
		}
	}

	destination := issues.FilePath(root, state, name)
	if err := saveIssue(root, doc, current.Path, destination); err != nil {
		return "", err
	}
	if claiming {
		if err := recordClaim(claims, name, doc.Get("owner"), doc.Get("bookmark")); err != nil {
			return "", err
		}
	}
	if state != "in-progress" && current.State == "in-progress" {
		releaseIssue(claims, name, warnings)
	}
	return relative(root, destination), nil
}

// checkClaim fails when the update would take an issue in progress from its owner: a start by a
// different owner, or an --owner change. With take, it warns instead. A start by the same owner
// changes nothing, so an agent can repeat it. An issue in progress with no owner can get one.
func checkClaim(name, currentState, state, owner string, o updateOptions, warnings io.Writer) error {
	if currentState != "in-progress" || state != "in-progress" || owner == "" {
		return nil
	}
	if !o.start && o.owner == nil {
		return nil
	}
	requested := valueOrEmpty(o.owner)
	if requested == owner {
		return nil
	}
	if !o.take {
		return fmt.Errorf("Issue '%s' is in progress, owned by %s. Select another issue, or to take it from %s, add --take.", name, owner, owner)
	}
	if requested == "" {
		return fmt.Errorf("--take needs the new owner. Give --owner, or set %s.", ownerVariable)
	}
	warn(warnings, fmt.Sprintf("Issue '%s' was owned by %s. Its owner is now %s.", name, owner, requested))
	return nil
}

func setParent(root, reference string, parent *string, warnings io.Writer) (string, error) {
	x := newIndex(root)
	name, issue, doc, err := loadIssue(x, reference)
	if err != nil {
		return "", err
	}
	value := ""
	if parent != nil {
		if value, err = parentValueFor(x, *parent, name, warnings); err != nil {
			return "", err
		}
	}
	doc.Set("parent", value)
	if err := doc.Save(issue.Path); err != nil {
		return "", err
	}
	return relative(root, issue.Path), nil
}

func setRemote(root, reference string, remote *string, warnings io.Writer) (string, error) {
	x := newIndex(root)
	_, issue, doc, err := loadIssue(x, reference)
	if err != nil {
		return "", err
	}
	value := ""
	if remote != nil {
		if value, err = remoteValue(*remote); err != nil {
			return "", err
		}
	}
	doc.Set("remote", value)
	if err := doc.Save(issue.Path); err != nil {
		return "", err
	}
	return relative(root, issue.Path), nil
}

// fillBody puts the text of the flags of new into the body of doc: the whole body from --body, or
// the text of each section flag in place of the template text of its section.
func fillBody(doc *issuefile.Document, o newOptions, title, resolution string) error {
	sectionFlags := o.context != nil || o.summary != nil || o.outOfScope != nil || o.notes != nil || len(o.criteria) > 0
	if o.body != nil {
		if sectionFlags {
			return errors.New("--body gives the whole body, so it cannot be used with --summary, --context, --criteria, --out-of-scope, or --notes.")
		}
		body, err := newBody(doc.Body, *o.body, title)
		if err != nil {
			return err
		}
		doc.Body = body
	}
	for _, section := range newSections {
		var text *string
		switch section.heading {
		case "Summary":
			text = o.summary
		case "Context":
			text = o.context
		case "Out of scope":
			text = o.outOfScope
		case "Notes":
			text = o.notes
		}
		if text != nil {
			if err := fillSection(doc, section.flag, section.heading, *text); err != nil {
				return err
			}
		}
	}
	if len(o.criteria) > 0 {
		box := "- [ ] "
		if o.state == "closed" && resolution == "completed" {
			box = "- [x] "
		}
		var items []string
		for _, criterion := range o.criteria {
			lines := markdown.SplitLines(strings.TrimSpace(criterion))
			if len(lines) == 0 {
				return errors.New("--criteria is empty. Give the text of the condition.")
			}
			items = append(items, box+lines[0])
			for _, line := range lines[1:] {
				items = append(items, "  "+strings.TrimSpace(line))
			}
		}
		if err := fillSection(doc, "--criteria", "Acceptance criteria", strings.Join(items, "\n")); err != nil {
			return err
		}
	}
	if o.message != nil {
		if o.state != "closed" {
			return errors.New("--message is the text of the Resolution section, so it needs --state closed.")
		}
		if err := fillSection(doc, "--message", "Resolution", *o.message); err != nil {
			return err
		}
	}
	return nil
}

// fillSection replaces the section heading of a new issue with text, with the checks of sisyphus
// edit. A template without the section makes flag an error.
func fillSection(doc *issuefile.Document, flag, heading, text string) error {
	if _, ok := markdown.Section(doc.Body, heading); !ok {
		return fmt.Errorf("%s fills the %s section, but issues/TEMPLATE.md has no %s section. Its sections are: %s.", flag, heading, heading, strings.Join(sectionNames(doc.Body), ", "))
	}
	return setSection(doc, "", heading, text, false)
}

// newBody returns text as the body of a new issue in place of the template body. text must have at
// least one section of the template, so that the commands that change a section still work. Without
// a "# " heading, the body gets one with the title.
func newBody(template []string, text, title string) ([]string, error) {
	lines := markdown.SplitLines(strings.TrimSpace(text))
	known := sectionNames(template)
	found := false
	hasTitle := false
	for _, index := range markdown.OutsideCodeFences(lines) {
		match := markdown.HeadingPattern.FindStringSubmatch(lines[index])
		if match == nil {
			continue
		}
		if markdown.HeadingLevel(lines[index]) == 1 {
			hasTitle = true
		}
		for _, name := range known {
			if strings.EqualFold(match[1], name) {
				found = true
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("--body has none of the sections of issues/TEMPLATE.md: %s. Give the sections as \"## <section>\" headings.", strings.Join(known, ", "))
	}
	body := []string{""}
	if !hasTitle {
		body = append(body, "# "+title, "")
	}
	body = append(body, lines...)
	if hasTitle {
		doc := &issuefile.Document{Body: body}
		setTitleHeading(doc, title)
		body = doc.Body
	}
	return body, nil
}

// warnTemplateSections warns when a section that work needs still holds the template text, and names
// the flags and the edit command that fill it.
func warnTemplateSections(doc *issuefile.Document, name string, warnings io.Writer) {
	var headings, flags []string
	for _, section := range requiredSections {
		if lines, ok := markdown.Section(doc.Body, section.heading); ok && isTemplateText(lines) {
			headings = append(headings, section.heading)
			flags = append(flags, section.flag)
		}
	}
	if len(headings) == 0 {
		return
	}
	warn(warnings, fmt.Sprintf("Issue '%s' has only template text in: %s. Give %s, or fill each section later with: sisyphus edit %s <section> \"<text>\"",
		name, strings.Join(headings, ", "), strings.Join(flags, ", "), name))
}

// editSection replaces the text of the section named heading in an issue's body, or with appendText adds
// text at the end of the section. An append to a section that holds only the template placeholder
// replaces the placeholder.
func editSection(root, reference, heading, text string, appendText bool) (string, error) {
	x := newIndex(root)
	name, issue, doc, err := loadIssue(x, reference)
	if err != nil {
		return "", err
	}
	if err := setSection(doc, name, heading, text, appendText); err != nil {
		return "", err
	}
	if err := doc.Save(issue.Path); err != nil {
		return "", err
	}
	return relative(root, issue.Path), nil
}

// setSection replaces the text of the section named heading in the body of doc, or with appendText
// adds it at the end. It checks the text the way sisyphus edit does: not empty, and no heading that
// would split the section.
func setSection(doc *issuefile.Document, name, heading, text string, appendText bool) error {
	lines := markdown.SplitLines(strings.TrimSpace(text))
	if len(lines) == 0 {
		return errors.New("The text is empty. Give the text for the section.")
	}
	start, _, ok := markdown.SectionBounds(doc.Body, heading)
	if !ok && strings.EqualFold(heading, checks.ScriptsSection) {
		// The Checks section is optional, and an issue from before it existed has none.
		for len(doc.Body) > 0 && strings.TrimSpace(doc.Body[len(doc.Body)-1]) == "" {
			doc.Body = doc.Body[:len(doc.Body)-1]
		}
		doc.Body = append(doc.Body, "", "## "+checks.ScriptsSection, "")
		start, _, ok = markdown.SectionBounds(doc.Body, heading)
	}
	if !ok || markdown.HeadingLevel(doc.Body[start]) < 2 {
		return fmt.Errorf("Issue '%s' has no section '%s'. Its sections are: %s.", name, heading, strings.Join(sectionNames(doc.Body), ", "))
	}
	// A heading at the level of the section or above would end the section inside the text, and make
	// a second section that a later edit could change instead of the real one.
	level := markdown.HeadingLevel(doc.Body[start])
	for _, index := range markdown.OutsideCodeFences(lines) {
		if markdown.HeadingPattern.MatchString(lines[index]) && markdown.HeadingLevel(lines[index]) <= level {
			return fmt.Errorf("The text has the heading %q, which would split the section '%s'. Use a heading with more than %d '#', or no heading.", lines[index], heading, level)
		}
	}
	if appendText {
		if current, _ := markdown.Section(doc.Body, heading); !isPlaceholder(current) {
			lines = slices.Concat(trimBlankLines(current), []string{""}, lines)
		}
	}
	doc.Body, _ = markdown.ReplaceSection(doc.Body, heading, lines)
	return nil
}

// appendToSection adds text at the end of the section named heading, after a blank line, or replaces
// the section when it holds only the template placeholder. A body without the section does not change.
func appendToSection(doc *issuefile.Document, heading, text string) {
	current, ok := markdown.Section(doc.Body, heading)
	if !ok {
		return
	}
	lines := []string{text}
	if !isPlaceholder(current) {
		lines = slices.Concat(trimBlankLines(current), []string{""}, lines)
	}
	doc.Body, _ = markdown.ReplaceSection(doc.Body, heading, lines)
}

// sectionNames returns the headings of the sections that editSection can change: every heading below the title.
func sectionNames(lines []string) []string {
	var names []string
	for _, index := range markdown.OutsideCodeFences(lines) {
		if match := markdown.HeadingPattern.FindStringSubmatch(lines[index]); match != nil && markdown.HeadingLevel(lines[index]) >= 2 {
			names = append(names, match[1])
		}
	}
	return names
}

// isPlaceholder reports whether a section holds only the template's "<...>" text, or nothing.
func isPlaceholder(lines []string) bool {
	text := strings.TrimSpace(strings.Join(lines, "\n"))
	return text == "" || strings.HasPrefix(text, "<") && strings.HasSuffix(text, ">") && strings.Count(text, ">\n") == 0
}

func trimBlankLines(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// remoteValue loosely validates and quotes a remote reference: it must be a URL with a scheme and a host.
func remoteValue(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("'%s' is not a URL.", raw)
	}
	return issuefile.Quote(raw), nil
}

// applyState sets the fields that follow from the state: only a closed issue has a resolution and a closed date.
func applyState(doc *issuefile.Document, state, resolution string) {
	closed := ""
	if state == "closed" {
		closed = today()
	}
	doc.Set("state", state)
	doc.Set("resolution", resolution)
	doc.Set("closed", closed)
}

func parentValueFor(x *issues.Index, reference, child string, warnings io.Writer) (string, error) {
	if issues.Name(reference) == "" {
		return "", fmt.Errorf("'%s' does not name an issue.", reference)
	}
	match, found, err := x.Match(issues.Name(reference))
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("The parent issue '%s' does not exist in %s.", issues.Name(reference), stateDirectoryList)
	}
	parent := match.Name
	if parent == child {
		return "", fmt.Errorf("Issue '%s' cannot be its own parent.", child)
	}
	if match.State == "closed" {
		warn(warnings, fmt.Sprintf("The parent issue '%s' is closed.", parent))
	}

	seen := map[string]bool{parent: true}
	for ancestor := parentName(x, parent); ancestor != "" && !seen[ancestor]; ancestor = parentName(x, ancestor) {
		if ancestor == child {
			return "", fmt.Errorf("Issue '%s' is already below '%s'. A parent of '%s' cannot be one of its sub-issues.", parent, child, child)
		}
		seen[ancestor] = true
	}
	return issuefile.Quote("[[" + parent + "]]"), nil
}

// parentName returns the full name of the parent of the issue name, or "" when it has none.
func parentName(x *issues.Index, name string) string {
	match, found, err := x.Match(name)
	if err != nil || !found {
		return ""
	}
	doc, err := x.Header(match)
	if err != nil {
		return ""
	}
	return x.Canonical(doc.Get("parent"))
}

type subIssue struct {
	name  string
	state string
}

func subIssues(x *issues.Index, name string) []subIssue {
	var result []subIssue
	x.Preload(x.All(), false)
	for _, issue := range x.All() {
		doc, err := x.Header(issue)
		if err != nil || x.Canonical(doc.Get("parent")) != name {
			continue
		}
		result = append(result, subIssue{name: issue.Name, state: issue.State})
	}
	return result
}

func setDependsOn(root, reference string, blocking *string, clear bool, warnings io.Writer) (string, error) {
	x := newIndex(root)
	name, issue, doc, err := loadIssue(x, reference)
	if err != nil {
		return "", err
	}
	current := issues.ParseDependsOn(doc.Get("depends-on"))
	switch {
	case blocking == nil: // clear is guaranteed true by the caller: clear every dependency
		current = nil
	case clear:
		target := x.Canonical(*blocking)
		kept := slices.DeleteFunc(slices.Clone(current), func(n string) bool { return x.Canonical(n) == target })
		if len(kept) == len(current) {
			has := "no dependencies"
			if len(current) > 0 {
				has = "these dependencies: " + strings.Join(current, ", ")
			}
			warn(warnings, fmt.Sprintf("Issue '%s' does not depend on '%s', so nothing was removed. It has %s.", name, issues.Name(*blocking), has))
			return relative(root, issue.Path), nil
		}
		current = kept
	default:
		added, err := dependsOnValueFor(x, *blocking, name, warnings)
		if err != nil {
			return "", err
		}
		if !slices.Contains(current, added) {
			current = append(current, added)
		}
	}
	doc.Set("depends-on", issues.FormatDependsOn(current))
	if err := doc.Save(issue.Path); err != nil {
		return "", err
	}
	return relative(root, issue.Path), nil
}

// dependsOnValueFor validates that child can depend on reference: it must name an existing issue,
// not be child itself, and not already (directly or transitively) depend on child, which would form
// a cycle.
func dependsOnValueFor(x *issues.Index, reference, child string, warnings io.Writer) (string, error) {
	if issues.Name(reference) == "" {
		return "", fmt.Errorf("'%s' does not name an issue.", reference)
	}
	match, found, err := x.Match(issues.Name(reference))
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("The issue '%s' does not exist in %s.", issues.Name(reference), stateDirectoryList)
	}
	blocking := match.Name
	if blocking == child {
		return "", fmt.Errorf("Issue '%s' cannot depend on itself.", child)
	}
	if dependsOnReaches(x, blocking, child, map[string]bool{}) {
		return "", fmt.Errorf("Issue '%s' already depends on '%s'. Adding this dependency would create a cycle.", blocking, child)
	}
	if match.State == "closed" {
		warn(warnings, fmt.Sprintf("The issue '%s' is closed.", blocking))
	}
	return blocking, nil
}

// dependsOnReaches reports whether target is reachable from start by following depends-on edges.
func dependsOnReaches(x *issues.Index, start, target string, seen map[string]bool) bool {
	if start == target {
		return true
	}
	if seen[start] {
		return false
	}
	seen[start] = true
	match, found, err := x.Match(start)
	if err != nil || !found {
		return false
	}
	doc, err := x.Header(match)
	if err != nil {
		return false
	}
	for _, next := range issues.ParseDependsOn(doc.Get("depends-on")) {
		if dependsOnReaches(x, x.Canonical(next), target, seen) {
			return true
		}
	}
	return false
}

// dependents returns every issue whose depends-on list includes name.
func dependents(x *issues.Index, name string) []subIssue {
	var result []subIssue
	x.Preload(x.All(), false)
	for _, issue := range x.All() {
		doc, err := x.Header(issue)
		if err != nil {
			continue
		}
		if slices.ContainsFunc(issues.ParseDependsOn(doc.Get("depends-on")), func(dep string) bool { return x.Canonical(dep) == name }) {
			result = append(result, subIssue{name: issue.Name, state: issue.State})
		}
	}
	return result
}

// nameClashes returns every Markdown file in the repo (sorted, relative to root) whose name without
// ".md" equals name, case-insensitively. A link to that bare name is ambiguous.
func nameClashes(root, name string) []string {
	return markdownNames(root)[strings.ToLower(name)]
}

// markdownNames reads the repo once and maps each Markdown file name, without ".md" and in lower
// case, to the sorted paths of the files that have it, relative to root.
func markdownNames(root string) map[string][]string {
	names := map[string][]string{}
	for _, file := range repoFiles(root) {
		base := filepath.Base(file)
		if hasSuffixFold(base, ".md") {
			key := strings.ToLower(trimMarkdownExtension(base))
			names[key] = append(names[key], relative(root, file))
		}
	}
	for _, paths := range names {
		slices.Sort(paths)
	}
	return names
}

var slugWordPattern = regexp.MustCompile(`[a-z0-9]+`)

// asciiSpellings covers the Latin letters that Unicode does not decompose into a base letter and a mark.
var asciiSpellings = strings.NewReplacer(
	"ß", "ss", "æ", "ae", "œ", "oe", "ø", "o", "ł", "l", "đ", "d", "ð", "d", "þ", "th",
	"ı", "i", "ħ", "h", "ŋ", "ng", "ŧ", "t",
)

// fillerWords add no meaning to an issue name. slugify drops them before it keeps 6 words, so that
// the 6 words carry the meaning of a long title.
var fillerWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "of": true, "to": true,
	"in": true, "on": true, "at": true, "by": true, "for": true, "with": true, "from": true,
	"into": true, "is": true, "are": true, "was": true, "were": true, "be": true,
}

// fillerWordList is fillerWords in sorted order, for help text.
func fillerWordList() string {
	words := make([]string, 0, len(fillerWords))
	for w := range fillerWords {
		words = append(words, w)
	}
	slices.Sort(words)
	return strings.Join(words, ", ")
}

// toASCII lowercases text and spells its letters in ASCII where it can: accents go, and
// asciiSpellings covers letters with no decomposition. A character with no ASCII form stays, and
// slugWordPattern then treats it as a separator.
func toASCII(text string) string {
	// NFKD can produce capitals, for example "™" -> "TM", so lowercase again after it.
	decomposed := strings.ToLower(norm.NFKD.String(asciiSpellings.Replace(strings.ToLower(text))))
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, decomposed)
}

// slugify turns text into a kebab-case ASCII name of 2-6 words, the shape namePattern requires, for
// example "Fix the naïve parser!" -> "fix-naive-parser". Filler words drop first, unless fewer than
// 2 words would remain.
func slugify(text string) (string, error) {
	words := slugWordPattern.FindAllString(toASCII(text), -1)
	if meaningful := slices.DeleteFunc(slices.Clone(words), func(w string) bool { return fillerWords[w] }); len(meaningful) >= 2 {
		words = meaningful
	}
	if len(words) > 6 {
		words = words[:6]
	}
	if len(words) < 2 {
		return "", fmt.Errorf("'%s' does not have enough words to make a valid issue name.", text)
	}
	return strings.Join(words, "-"), nil
}

// uniqueSlug makes a slug from text and, if it already names a file in the repo, appends -2, -3, and
// so on until it does not, trimming words from the base as needed to stay within namePattern's 6-word
// limit. The result always matches namePattern.
func uniqueSlug(root, text string) (string, error) {
	base, err := slugify(text)
	if err != nil {
		return "", err
	}
	names := markdownNames(root)
	if len(names[base]) == 0 {
		return base, nil
	}
	words := strings.Split(base, "-")
	for n := 2; ; n++ {
		suffixed := words
		if len(words)+1 > 6 {
			suffixed = words[:5]
		}
		candidate := strings.Join(append(append([]string{}, suffixed...), strconv.Itoa(n)), "-")
		if len(names[candidate]) == 0 {
			return candidate, nil
		}
	}
}

// saveIssue writes the document to "from" and moves it to "to", the directory of its state. It
// moves the file through git when git tracks it, so the move lands in the git index as a rename
// instead of as an untracked delete-and-add. A file that git does not track gets a plain rename:
// git mv refuses it. In a colocated jj repo that is every file that jj has not committed yet, and
// jj detects the rename from content when it next snapshots the working copy.
func saveIssue(root string, doc *issuefile.Document, from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	if err := doc.Save(from); err != nil {
		return err
	}
	if from == to {
		return nil
	}
	return moveIssueFile(root, from, to)
}

// moveIssueFile moves the file of an issue from "from" to "to", through git when git tracks it (see
// saveIssue), and removes the directories that the move leaves empty.
func moveIssueFile(root, from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	var err error
	if usesGit(root) && gitTracks(root, from) {
		err = gitMove(root, from, to)
	} else {
		err = os.Rename(from, to)
	}
	if err != nil {
		return err
	}
	removeEmptyDirectories(root, filepath.Dir(from))
	return nil
}

// removeEmptyDirectories removes dir and each directory above it that is now empty, up to but not
// including the state directory, for example issues/open. os.Remove fails for a directory that is
// not empty, which ends the walk.
func removeEmptyDirectories(root, dir string) {
	issues := filepath.Join(root, "issues")
	for filepath.Dir(dir) != issues && dir != issues && strings.HasPrefix(dir, issues) {
		if os.Remove(dir) != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

// usesJJ reports whether root is the root of a jj repo or workspace. sisyphus warns about a missing
// bookmark only there: in a repo without jj, the warning would be about a tool that is not used.
func usesJJ(root string) bool {
	info, err := os.Stat(filepath.Join(root, ".jj"))
	return err == nil && info.IsDir()
}

// usesGit reports whether root is the root of a git repo (colocated git+jj, or git alone).
func usesGit(root string) bool {
	_, err := os.Stat(filepath.Join(root, ".git"))
	return err == nil
}

// gitTracks reports whether the git index of root has the file at path.
func gitTracks(root, path string) bool {
	cmd := exec.Command("git", "ls-files", "--error-unmatch", "--", path)
	cmd.Dir = root
	return cmd.Run() == nil
}

func gitMove(root, from, to string) error {
	cmd := exec.Command("git", "mv", from, to)
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git mv %s %s: %w: %s", relative(root, from), relative(root, to), err, strings.TrimSpace(string(output)))
	}
	return nil
}

// validateTags rejects a tag with whitespace in a comma-separated list. Obsidian reads the tags
// field as tags, and a tag there cannot contain a space.
func validateTags(raw string) error {
	for _, tag := range issuefile.ParseList(raw) {
		if strings.IndexFunc(tag, unicode.IsSpace) >= 0 {
			return fmt.Errorf("The tag '%s' has a space. A tag is one word; use '%s'.", tag, strings.Join(strings.Fields(tag), "-"))
		}
	}
	return nil
}

// formatTags parses a comma-separated list into the frontmatter's bracketed form, in lowercase, for
// example "plan, Widget-Scheduler ,,repo" -> "[plan, widget-scheduler, repo]". Tags are stored in
// lowercase, like the built-in tags, and compared without regard to case (see containsFold).
func formatTags(raw string) string {
	return issuefile.FormatList(issuefile.ParseList(strings.ToLower(raw)))
}

// containsFold reports whether items contains value, without regard to case.
func containsFold(items []string, value string) bool {
	return slices.ContainsFunc(items, func(item string) bool { return strings.EqualFold(item, value) })
}

// addToList appends value to the frontmatter list field key, unless it is already there.
func addToList(doc *issuefile.Document, key, value string) {
	items := issuefile.ParseList(doc.Get(key))
	if !slices.Contains(items, value) {
		items = append(items, value)
	}
	doc.Set(key, issuefile.FormatList(items))
}

func checkResolution(state, resolution, unexpectedMessage string) error {
	if state != "closed" && resolution != "" {
		return errors.New(unexpectedMessage)
	}
	return nil
}

// resolveResolution defaults an empty resolution to "completed" when closing, the common case, so
// --resolution is only needed to mark an issue "abandoned". An explicit --resolution always wins.
func resolveResolution(state, resolution string) string {
	if state == "closed" && resolution == "" {
		return "completed"
	}
	return resolution
}

// deferredValue writes a deferred-from reference: an issue becomes a wikilink to its full name, and
// any other value with "/" is a bookmark, written as it is. A wikilink, or a value without "/", that
// names no issue is still written, as a wikilink, with a warning: it may name an issue that was
// removed on purpose, but it is more often a typo.
func deferredValue(x *issues.Index, reference string, warnings io.Writer) (string, error) {
	r := strings.TrimSpace(reference)
	explicitLink := strings.HasPrefix(r, "[[")
	match, found, err := x.Match(issues.Name(r))
	if err != nil {
		return "", err
	}
	switch {
	case found && !explicitLink:
		return issuefile.Quote("[[" + match.Name + "]]"), nil
	case found:
		return issuefile.Quote(r), nil
	case strings.Contains(r, "/") && !explicitLink:
		return issuefile.Quote(r), nil
	}
	warn(warnings, fmt.Sprintf("--deferred-from names no issue: '%s'. It is written as the link [[%s]]. A bookmark must contain '/'.", issues.Name(r), issues.Name(r)))
	if explicitLink {
		return issuefile.Quote(r), nil
	}
	return issuefile.Quote("[[" + issues.Name(r) + "]]"), nil
}

func capitalize(text string) string {
	if text == "" {
		return text
	}
	first, size := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(first)) + text[size:]
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// issueView is every frontmatter field of an issue, plus its body, for "sisyphus show".
type issueView struct {
	Name         string            `json:"name"`
	Title        string            `json:"title"`
	State        string            `json:"state"`
	Resolution   string            `json:"resolution,omitempty"`
	Priority     string            `json:"priority"`
	Effort       string            `json:"effort"`
	Tags         []string          `json:"tags,omitempty"`
	Created      string            `json:"created"`
	Closed       string            `json:"closed,omitempty"`
	Owner        string            `json:"owner,omitempty"`
	Approver     string            `json:"approver,omitempty"`
	Bookmark     string            `json:"bookmark,omitempty"`
	Workspaces   []string          `json:"workspaces,omitempty"`
	DeferredFrom string            `json:"deferred-from,omitempty"`
	Parent       string            `json:"parent,omitempty"`
	DependsOn    []string          `json:"depends-on,omitempty"`
	Remote       string            `json:"remote,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	Body         string            `json:"body"`
}

// newIssueView returns the JSON form of an issue. Without all, the body leaves out the sections that
// hold only template text, as show does, because they tell an author what to write, not a reader what
// the issue is.
func newIssueView(name string, doc *issuefile.Document, all bool) issueView {
	body := doc.Body
	if !all {
		body = withoutTemplateSections(body)
	}
	return issueView{
		Name:         name,
		Title:        doc.Get("title"),
		State:        doc.Get("state"),
		Resolution:   doc.Get("resolution"),
		Priority:     doc.Get("priority"),
		Effort:       doc.Get("effort"),
		Tags:         issuefile.ParseList(doc.Get("tags")),
		Created:      doc.Get("created"),
		Closed:       doc.Get("closed"),
		Owner:        doc.Get("owner"),
		Approver:     doc.Get("approver"),
		Bookmark:     doc.Get("bookmark"),
		Workspaces:   issuefile.ParseList(doc.Get("workspaces")),
		DeferredFrom: doc.Get("deferred-from"),
		Parent:       doc.Get("parent"),
		DependsOn:    issues.ParseDependsOn(doc.Get("depends-on")),
		Remote:       doc.Get("remote"),
		Metadata:     issuefile.ParseMetadata(doc.Get("metadata")),
		Body:         strings.Join(body, "\n"),
	}
}
