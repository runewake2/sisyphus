// Package checks reads the acceptance checks of an issue: the checkbox items of its Acceptance criteria
// section, their check lines, the scripts of its Checks section, and the result fields that
// sisyphus run-checks writes on a criterion line.
package checks

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/runewake2/sisyphus/internal/markdown"
	"github.com/runewake2/sisyphus/internal/wikilink"
)

// CriteriaSection is the heading of the section whose checkbox items can carry a check.
const CriteriaSection = "Acceptance criteria"

// ScriptsSection is the heading of the section at the end of an issue that holds the check scripts.
const ScriptsSection = "Checks"

// Languages are the languages of the fence of a check script, which run-checks can run.
var Languages = []string{"sh", "bash", "nu", "python"}

// LanguageList is Languages, for messages and docs.
const LanguageList = "sh, bash, nu, or python"

var (
	criterionPattern = regexp.MustCompile(`^(\s*)[-*+] \[([ xX/-])\](?:\s+(.*))?$`)
	resultField      = regexp.MustCompile(`\s*\[(failed|last-run)::\s*([^\]]*?)\s*\]`)
	doneDate         = regexp.MustCompile(`\s*✅\x{FE0F}?\s*(\d{4}-\d{2}-\d{2})`)
	// tasksTail is the run of Tasks fields at the end of a task line, where Tasks reads them.
	tasksTail         = regexp.MustCompile(`(?:\s+(?:(?:📅|⏳|🛫|➕|✅|❌)\x{FE0F}?\s*\d{4}-\d{2}-\d{2}|[🔺⏫🔼🔽⏬]\x{FE0F}?|(?:🆔|⛔)\x{FE0F}?\s*[\w,-]+))+\s*$`)
	checkLinePattern  = regexp.MustCompile(`^(\s*)check:(.*)$`)
	scriptLinkPattern = regexp.MustCompile(`^\[\[#([^\[\]|#]+)\]\]$`)
	scriptNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// Criterion is one checkbox item of the Acceptance criteria section. Its check is a command or the
// name of a script, or neither. Line and CheckLine are indexes in the body; CheckLine is -1 when the
// item has no check. Status is the character in the box: ' ', 'x', '/' (in progress), or '-'
// (cancelled). Text leaves out the result fields that run-checks writes.
type Criterion struct {
	Line      int
	Text      string
	Status    byte
	Done      bool
	Command   string
	Script    string
	CheckLine int
	Results   Results
}

// Results are the results that run-checks keeps on a criterion line: the date that the check
// started to pass (the Tasks done date ✅), the date that it started to fail ([failed:: …]), and the
// date of the last run ([last-run:: …]).
type Results struct {
	PassingSince, FailingSince, LastRun string
}

// Cancelled reports whether the criterion has the Tasks status cancelled, which run-checks skips.
func (c Criterion) Cancelled() bool {
	return c.Status == '-'
}

// ReadResults returns the result fields of the text of a criterion, and the text without them. A
// field in inline code is text, for example in a criterion about the fields.
func ReadResults(text string) (Results, string) {
	var r Results
	text = withoutResultFields(text, func(name, value string) {
		if name == "failed" {
			r.FailingSince = value
		} else {
			r.LastRun = value
		}
	})
	if tail := tasksTail.FindString(text); tail != "" {
		if m := doneDate.FindStringSubmatch(tail); m != nil {
			r.PassingSince = m[1]
		}
		text = text[:len(text)-len(tail)] + doneDate.ReplaceAllString(tail, "")
	}
	return r, strings.TrimSpace(text)
}

// withoutResultFields returns text without the result fields outside its code spans, and calls
// found with the name and the value of each field that it removes.
func withoutResultFields(text string, found func(name, value string)) string {
	var b strings.Builder
	last := 0
	remove := func(part string) string {
		for _, m := range resultField.FindAllStringSubmatch(part, -1) {
			found(m[1], m[2])
		}
		return resultField.ReplaceAllString(part, "")
	}
	for _, span := range wikilink.InlineCodePattern.FindAllStringIndex(text, -1) {
		b.WriteString(remove(text[last:span[0]]))
		b.WriteString(text[span[0]:span[1]])
		last = span[1]
	}
	b.WriteString(remove(text[last:]))
	return b.String()
}

// CheckedLine returns the criterion line with the result of a run on date: the box, the done date
// of Tasks for a pass, [failed:: …] for a failure, and [last-run:: date]. A result that is the
// same as before keeps its date. The Dataview fields go before the Tasks fields, which Tasks reads
// only at the end of the line. A failure keeps an in-progress box "[/]".
func CheckedLine(line string, pass bool, date string) string {
	m := criterionPattern.FindStringSubmatchIndex(line)
	if m == nil {
		return line
	}
	status := line[m[4]]
	old, _ := ReadResults(line[m[5]+1:])
	body := withoutResultFields(line[m[5]+1:], func(string, string) {})
	tail := tasksTail.FindString(body)
	core := strings.TrimRight(body[:len(body)-len(tail)], " \t")
	tail = doneDate.ReplaceAllString(tail, "")
	wasPassing := status == 'x' || status == 'X'
	mark, fields := byte(' '), ""
	switch {
	case pass:
		mark = 'x'
		since := old.PassingSince
		if !wasPassing || since == "" {
			since = date
		}
		tail += " ✅ " + since
	default:
		if status == '/' {
			mark = '/'
		}
		since := old.FailingSince
		if wasPassing || since == "" {
			since = date
		}
		fields = " [failed:: " + since + "]"
	}
	fields += " [last-run:: " + date + "]"
	return line[:m[4]] + string(mark) + "]" + core + fields + strings.TrimRight(tail, " \t")
}

// Key identifies the check of a criterion: its command, or "#" and the name of its script.
func (c Criterion) Key() string {
	if c.Script != "" {
		return "#" + c.Script
	}
	return c.Command
}

// Script is one check script of the Checks section. Line is the index of its heading in the body.
type Script struct {
	Name     string
	Language string
	Line     int
	Code     []string
}

// Problem is a check line that run-checks cannot use. Line is an index in the body.
type Problem struct {
	Line    int
	Message string
}

// ParseCriteria returns the checkbox items of the Acceptance criteria section of body, each with its
// check, and the check lines that are not valid. A check line is "check: `<command>`", indented
// below its item.
func ParseCriteria(body []string) ([]Criterion, []Problem) {
	start, end, ok := markdown.SectionBounds(body, CriteriaSection)
	if !ok {
		return nil, nil
	}
	section := body[start+1 : end]
	var criteria []Criterion
	var problems []Problem
	current, currentIndent := -1, 0
	for _, i := range markdown.OutsideCodeFences(section) {
		line, index := section[i], start+1+i
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if match := criterionPattern.FindStringSubmatch(line); match != nil {
			results, text := ReadResults(match[3])
			criteria = append(criteria, Criterion{Line: index, Text: text, Status: match[2][0], Done: match[2] == "x" || match[2] == "X", CheckLine: -1, Results: results})
			current, currentIndent = len(criteria)-1, indent
			continue
		}
		match := checkLinePattern.FindStringSubmatch(line)
		if match == nil {
			if indent <= currentIndent {
				current = -1
			}
			continue
		}
		switch {
		case current < 0 || indent <= currentIndent:
			problems = append(problems, Problem{index, "the check: line is not indented below a checkbox item such as \"- [ ] <condition>\""})
		case criteria[current].CheckLine >= 0:
			problems = append(problems, Problem{index, "the criterion has more than one check: line"})
		default:
			value := strings.TrimSpace(match[2])
			if link := scriptLinkPattern.FindStringSubmatch(value); link != nil {
				criteria[current].Script, criteria[current].CheckLine = strings.TrimSpace(link[1]), index
				continue
			}
			command, err := CodeSpan(value)
			if err != nil {
				problems = append(problems, Problem{index, "the check: line " + err.Error()})
				continue
			}
			criteria[current].Command, criteria[current].CheckLine = command, index
		}
	}
	return criteria, problems
}

// ParseChecks returns the criteria and the scripts of an issue body, and every problem of their
// check lines and scripts, also a check that names a script that does not exist.
func Parse(body []string) ([]Criterion, map[string]Script, []Problem) {
	criteria, problems := ParseCriteria(body)
	scripts, scriptProblems := ParseScripts(body)
	problems = append(problems, scriptProblems...)
	for _, c := range criteria {
		if c.Script != "" {
			if _, ok := scripts[c.Script]; !ok {
				problems = append(problems, Problem{c.CheckLine, fmt.Sprintf("the check [[#%s]] names no script: add a heading \"### %s\" with a code block to the %s section", c.Script, c.Script, ScriptsSection)})
			}
		}
	}
	slices.SortStableFunc(problems, func(a, b Problem) int { return a.Line - b.Line })
	return criteria, scripts, problems
}

// ParseScripts returns the scripts of the Checks section of body: the first level-2 heading
// "Checks". Each "###" heading below it names one script, and holds exactly one fenced code block,
// whose language selects the interpreter.
func ParseScripts(body []string) (map[string]Script, []Problem) {
	start, end := -1, len(body)
	var outer markdown.Fence
	for i, line := range body {
		if outer.InCode(line) {
			continue
		}
		match := markdown.HeadingPattern.FindStringSubmatch(line)
		if match == nil || markdown.HeadingLevel(line) > 2 {
			continue
		}
		if start >= 0 {
			end = i
			break
		}
		if markdown.HeadingLevel(line) == 2 && strings.EqualFold(match[1], ScriptsSection) {
			start = i
		}
	}
	scripts := map[string]Script{}
	if start < 0 {
		return scripts, nil
	}
	var problems []Problem
	add := func(line int, format string, args ...any) {
		problems = append(problems, Problem{line, fmt.Sprintf(format, args...)})
	}
	var current *Script
	finish := func() {
		if current == nil {
			return
		}
		if current.Language == "" {
			add(current.Line, "the script %q has no code block below its heading", current.Name)
		} else if _, taken := scripts[current.Name]; taken {
			add(current.Line, "the script name %q is used twice in the %s section", current.Name, ScriptsSection)
		} else {
			scripts[current.Name] = *current
		}
		current = nil
	}
	var f markdown.Fence
	blockStart, blockCount := -1, 0
	for i := start + 1; i < end; i++ {
		line := body[i]
		wasOpen := f.Open()
		inCode := f.InCode(line)
		switch {
		case !wasOpen && inCode:
			blockStart = i
			if current == nil {
				add(i, "the code block in the %s section is not below a \"### <script-name>\" heading", ScriptsSection)
				continue
			}
			if blockCount++; blockCount > 1 {
				add(i, "the script %q has more than one code block", current.Name)
				continue
			}
			info := strings.Fields(strings.TrimLeft(strings.TrimSpace(line), "`~"))
			language := ""
			if len(info) > 0 {
				language = info[0]
			}
			if !slices.Contains(Languages, language) {
				add(i, "the script %q has the language %q: use %s", current.Name, language, LanguageList)
				language = "?"
			}
			current.Language = language
		case wasOpen && !f.Open():
			blockStart = -1
		case inCode:
			if current != nil && blockCount == 1 && current.Language != "?" {
				current.Code = append(current.Code, line)
			}
		case markdown.HeadingPattern.MatchString(line) && markdown.HeadingLevel(line) == 3:
			finish()
			name := markdown.HeadingPattern.FindStringSubmatch(line)[1]
			if !scriptNamePattern.MatchString(name) {
				add(i, "the script name %q is not lowercase kebab-case, for example claims-survive-restart", name)
			}
			current, blockCount = &Script{Name: name, Line: i}, 0
		}
	}
	if f.Open() {
		add(blockStart, "the code block has no closing fence")
		current = nil
	}
	finish()
	return scripts, problems
}

// ValidScriptName reports whether name is a valid name of a check script: lowercase kebab-case.
func ValidScriptName(name string) bool {
	return scriptNamePattern.MatchString(name)
}

// CodeSpan returns the content of text when text is exactly one Markdown code span. A command that
// holds a backtick goes in a span with a longer run of backticks, as in CommonMark.
func CodeSpan(text string) (string, error) {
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
		// CommonMark strips one space on each side, so that a command can start or end with a backtick.
		if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.TrimSpace(content) != "" {
			content = content[1 : len(content)-1]
		}
		if strings.TrimSpace(content) == "" {
			return "", errors.New("has an empty command")
		}
		return content, nil
	}
}
