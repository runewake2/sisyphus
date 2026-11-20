package tracker

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The rules of this file follow parseChecks in sisyphus (cmd/sisyphus/checks.go), so that the
// dashboard shows the checks that sisyphus run-checks runs, and the problems that sisyphus lint reports.

const (
	criteriaSection = "Acceptance criteria"
	scriptsSection  = "Checks"
)

// interpreters are the languages of a check script fence that sisyphus run-checks can run.
var interpreters = []string{"sh", "bash", "nu", "python"}

// Criterion is one checkbox item of the Acceptance criteria section. Its check is Command, or the
// script Script, or neither. Line is the line of the item in the file. Status is todo, in-progress
// ("[/]"), done, or cancelled ("[-]"). PassingSince, FailingSince, and LastRun are the results that
// sisyphus run-checks keeps on the line; Text leaves them out.
type Criterion struct {
	Text         string `json:"text"`
	Done         bool   `json:"done"`
	Status       string `json:"status"`
	Command      string `json:"command,omitempty"`
	Script       string `json:"script,omitempty"`
	Line         int    `json:"line"`
	PassingSince string `json:"passingSince,omitempty"`
	FailingSince string `json:"failingSince,omitempty"`
	LastRun      string `json:"lastRun,omitempty"`
}

var taskStatuses = map[string]string{" ": "todo", "x": "done", "X": "done", "/": "in-progress", "-": "cancelled"}

var (
	resultField = regexp.MustCompile(`\s*\[(failed|last-run)::\s*([^\]]*?)\s*\]`)
	doneDate    = regexp.MustCompile(`\s*✅\x{FE0F}?\s*(\d{4}-\d{2}-\d{2})`)
	tasksTail   = regexp.MustCompile(`(?:\s+(?:(?:📅|⏳|🛫|➕|✅|❌)\x{FE0F}?\s*\d{4}-\d{2}-\d{2}|[🔺⏫🔼🔽⏬]\x{FE0F}?|(?:🆔|⛔)\x{FE0F}?\s*[\w,-]+))+\s*$`)
	inlineCode  = regexp.MustCompile("`[^`]*`")
)

// readResults sets the result fields of c from the text of a criterion line, and returns the text
// without them. A field in inline code is text, as sisyphus readResults reads it.
func readResults(c *Criterion, text string) string {
	var b strings.Builder
	last := 0
	remove := func(part string) string {
		for _, m := range resultField.FindAllStringSubmatch(part, -1) {
			if m[1] == "failed" {
				c.FailingSince = m[2]
			} else {
				c.LastRun = m[2]
			}
		}
		return resultField.ReplaceAllString(part, "")
	}
	for _, span := range inlineCode.FindAllStringIndex(text, -1) {
		b.WriteString(remove(text[last:span[0]]))
		b.WriteString(text[span[0]:span[1]])
		last = span[1]
	}
	b.WriteString(remove(text[last:]))
	text = b.String()
	if tail := tasksTail.FindString(text); tail != "" {
		if m := doneDate.FindStringSubmatch(tail); m != nil {
			c.PassingSince = m[1]
		}
		text = text[:len(text)-len(tail)] + doneDate.ReplaceAllString(tail, "")
	}
	return strings.TrimSpace(text)
}

// Script is one check script of the Checks section. Line is the line of its heading in the file.
type Script struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Lines    int    `json:"lines"`
	Line     int    `json:"line"`
}

var (
	anyHeading        = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*\s*$`)
	criterionPattern  = regexp.MustCompile(`^(\s*)[-*+] \[([ xX/-])\](?:\s+(.*))?$`)
	checkLinePattern  = regexp.MustCompile(`^(\s*)check:(.*)$`)
	scriptLinkPattern = regexp.MustCompile(`^\[\[#([^\[\]|#]+)\]\]$`)
	scriptNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// criteriaProblem is a check line or a script that sisyphus run-checks refuses. line is an index in
// the lines of the body.
type criteriaProblem struct {
	line    int
	problem string
}

// fence follows the fenced code blocks of Markdown as CommonMark does: a block closes only with a
// line of the same character, at least as long as the opening fence, and nothing else.
type fence struct {
	char   byte
	length int
}

// inCode reads the next line, and reports whether the line is a fence line or is inside a block.
func (f *fence) inCode(line string) bool {
	trimmed := strings.TrimSpace(line)
	char, n := fenceRun(trimmed)
	if f.length == 0 {
		if n < 3 || char == '`' && strings.Contains(trimmed[n:], "`") {
			return false
		}
		f.char, f.length = char, n
		return true
	}
	if char == f.char && n >= f.length && strings.TrimSpace(trimmed[n:]) == "" {
		f.length = 0
	}
	return true
}

func (f *fence) open() bool { return f.length > 0 }

func fenceRun(text string) (byte, int) {
	if text == "" || text[0] != '`' && text[0] != '~' {
		return 0, 0
	}
	n := 1
	for n < len(text) && text[n] == text[0] {
		n++
	}
	return text[0], n
}

func headingDepth(line string) int {
	return len(line) - len(strings.TrimLeft(line, "#"))
}

func splitBody(body string) []string {
	return strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
}

// parseChecks returns the criteria and the scripts of an issue body, and every problem of their
// check lines and scripts, also a check that names no script.
func parseChecks(body string) ([]Criterion, []Script, []criteriaProblem) {
	lines := splitBody(body)
	criteria, problems := parseCriteria(lines)
	scripts, scriptProblems := parseScripts(lines)
	problems = append(problems, scriptProblems...)
	for _, c := range criteria {
		if c.Script != "" && !slices.ContainsFunc(scripts, func(s Script) bool { return s.Name == c.Script }) {
			problems = append(problems, criteriaProblem{c.Line, fmt.Sprintf("the check [[#%s]] names no script: add a heading \"### %s\" with a code block to the %s section", c.Script, c.Script, scriptsSection)})
		}
	}
	slices.SortStableFunc(problems, func(a, b criteriaProblem) int { return a.line - b.line })
	return criteria, scripts, problems
}

// parseCriteria returns the checkbox items of the Acceptance criteria section, and the check lines
// that are not valid. Criterion.Line is an index in lines here.
func parseCriteria(lines []string) ([]Criterion, []criteriaProblem) {
	start, end, ok := criteriaBounds(lines)
	if !ok {
		return nil, nil
	}
	var criteria []Criterion
	var problems []criteriaProblem
	current, currentIndent, hasCheck := -1, 0, false
	var f fence
	for i := start + 1; i < end; i++ {
		line := lines[i]
		if f.inCode(line) || strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if m := criterionPattern.FindStringSubmatch(line); m != nil {
			c := Criterion{Status: taskStatuses[m[2]], Done: m[2] == "x" || m[2] == "X", Line: i}
			c.Text = readResults(&c, m[3])
			criteria = append(criteria, c)
			current, currentIndent, hasCheck = len(criteria)-1, indent, false
			continue
		}
		m := checkLinePattern.FindStringSubmatch(line)
		if m == nil {
			if indent <= currentIndent {
				current = -1
			}
			continue
		}
		switch {
		case current < 0 || indent <= currentIndent:
			problems = append(problems, criteriaProblem{i, `the check: line is not indented below a checkbox item such as "- [ ] <condition>"`})
		case hasCheck:
			problems = append(problems, criteriaProblem{i, "the criterion has more than one check: line"})
		default:
			value := strings.TrimSpace(m[2])
			if link := scriptLinkPattern.FindStringSubmatch(value); link != nil {
				criteria[current].Script, hasCheck = strings.TrimSpace(link[1]), true
				continue
			}
			command, err := codeSpan(value)
			if err != nil {
				problems = append(problems, criteriaProblem{i, "the check: line " + err.Error()})
				continue
			}
			criteria[current].Command, hasCheck = command, true
		}
	}
	return criteria, problems
}

// criteriaBounds finds the Acceptance criteria heading, at any level, and the next heading at the
// same or a higher level, outside fenced code.
func criteriaBounds(lines []string) (start, end int, ok bool) {
	end = len(lines)
	level := 0
	var f fence
	for i, line := range lines {
		if f.inCode(line) {
			continue
		}
		m := anyHeading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if !ok {
			if strings.EqualFold(m[1], criteriaSection) {
				start, level, ok = i, headingDepth(line), true
			}
			continue
		}
		if headingDepth(line) <= level {
			return start, i, true
		}
	}
	return start, end, ok
}

// parseScripts returns the scripts of the first "## Checks" section: each "###" heading below it
// names one script, with exactly one fenced code block. Script.Line is an index in lines here.
func parseScripts(lines []string) ([]Script, []criteriaProblem) {
	start, end := -1, len(lines)
	var outer fence
	for i, line := range lines {
		if outer.inCode(line) {
			continue
		}
		m := anyHeading.FindStringSubmatch(line)
		if m == nil || headingDepth(line) > 2 {
			continue
		}
		if start >= 0 {
			end = i
			break
		}
		if headingDepth(line) == 2 && strings.EqualFold(m[1], scriptsSection) {
			start = i
		}
	}
	if start < 0 {
		return nil, nil
	}
	var scripts []Script
	var problems []criteriaProblem
	add := func(line int, format string, args ...any) {
		problems = append(problems, criteriaProblem{line, fmt.Sprintf(format, args...)})
	}
	var current *Script
	blocks, blockStart := 0, -1
	finish := func() {
		switch {
		case current == nil:
		case current.Language == "":
			add(current.Line, "the script %q has no code block below its heading", current.Name)
		case slices.ContainsFunc(scripts, func(s Script) bool { return s.Name == current.Name }):
			add(current.Line, "the script name %q is used twice in the %s section", current.Name, scriptsSection)
		default:
			scripts = append(scripts, *current)
		}
		current = nil
	}
	var f fence
	for i := start + 1; i < end; i++ {
		line := lines[i]
		wasOpen := f.open()
		inCode := f.inCode(line)
		switch {
		case !wasOpen && inCode:
			blockStart = i
			if current == nil {
				add(i, "the code block in the %s section is not below a \"### <script-name>\" heading", scriptsSection)
				continue
			}
			if blocks++; blocks > 1 {
				add(i, "the script %q has more than one code block", current.Name)
				continue
			}
			info := strings.Fields(strings.TrimLeft(strings.TrimSpace(line), "`~"))
			language := ""
			if len(info) > 0 {
				language = info[0]
			}
			if !slices.Contains(interpreters, language) {
				add(i, "the script %q has the language %q: use sh, bash, nu, or python", current.Name, language)
				if language == "" {
					language = "none"
				}
			}
			current.Language = language
		case wasOpen && !f.open():
		case inCode:
			if current != nil && blocks == 1 {
				current.Lines++
			}
		case anyHeading.MatchString(line) && headingDepth(line) == 3:
			finish()
			name := anyHeading.FindStringSubmatch(line)[1]
			if !scriptNamePattern.MatchString(name) {
				add(i, "the script name %q is not lowercase kebab-case, for example claims-survive-restart", name)
			}
			current, blocks = &Script{Name: name, Line: i}, 0
		}
	}
	if f.open() {
		add(blockStart, "the code block has no closing fence")
		current = nil
	}
	finish()
	return scripts, problems
}

// codeSpan returns the content of text when text is exactly one Markdown code span.
func codeSpan(text string) (string, error) {
	fence := len(text) - len(strings.TrimLeft(text, "`"))
	if fence == 0 {
		return "", errors.New("has no command in backticks and no script link, for example check: `go test ./...` or check: [[#script-name]]")
	}
	ticks := strings.Repeat("`", fence)
	rest := text[fence:]
	for offset := 0; ; {
		close := strings.Index(rest[offset:], ticks)
		if close < 0 {
			return "", errors.New("has no closing " + ticks)
		}
		close += offset
		after := close + fence
		if after < len(rest) && rest[after] == '`' {
			offset = after + len(rest[after:]) - len(strings.TrimLeft(rest[after:], "`"))
			continue
		}
		if strings.TrimSpace(rest[after:]) != "" {
			return "", errors.New("has text after the command; put only the command on the line")
		}
		content := rest[:close]
		if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.TrimSpace(content) != "" {
			content = content[1 : len(content)-1]
		}
		if strings.TrimSpace(content) == "" {
			return "", errors.New("has an empty command")
		}
		return content, nil
	}
}
