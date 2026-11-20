package tracker

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/runewake2/sisyphus/internal/checks"
	"github.com/runewake2/sisyphus/internal/markdown"
	"github.com/runewake2/sisyphus/internal/wikilink"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

// Section is one "## " section of an issue body, rendered to HTML.
type Section struct {
	Heading string `json:"heading"`
	ID      string `json:"id"`
	HTML    string `json:"html"`
	// Empty is true for a section that holds only template placeholders, such as the Resolution of
	// an open issue.
	Empty bool `json:"empty"`
}

// Renderer turns issue Markdown into HTML. Wikilinks to issues become dashboard links; other
// wikilinks open the note in Obsidian.
type Renderer struct {
	// Vault is the Obsidian vault name for links to notes that are not issues.
	Vault string
	md    goldmark.Markdown
}

// NewRenderer returns a Renderer for the Obsidian vault with this name.
func NewRenderer(vault string) *Renderer {
	return &Renderer{
		Vault: vault,
		md: goldmark.New(
			goldmark.WithExtensions(extension.GFM, extension.Footnote),
			goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		),
	}
}

var (
	// A template placeholder starts with an uppercase letter, as in "<One or two sentences.>", so
	// that it never matches an HTML tag.
	placeholderPattern = regexp.MustCompile(`<[A-Z][^<>]*>`)
	emptyResidue       = regexp.MustCompile(`^[\s\-*+]*(\[ \])?[\s\-*+]*$`)
	sectionHeading     = regexp.MustCompile(`^##\s+(.+?)\s*#*\s*$`)
	titleHeading       = regexp.MustCompile(`^#\s+`)
	nonWord            = regexp.MustCompile(`[^a-z0-9]+`)
)

// Sections splits the issue body at its "## " headings and renders each section. Text before the
// first "## " heading, other than the "# " title, becomes a section with no heading.
func (r *Renderer) Sections(t *Tracker, issue *Issue) []Section {
	type raw struct {
		heading string
		lines   []string
	}
	var parts []raw
	cur := raw{}
	var f markdown.Fence
	for _, line := range strings.Split(issue.body, "\n") {
		if !f.InCode(line) {
			if m := sectionHeading.FindStringSubmatch(line); m != nil {
				parts = append(parts, cur)
				cur = raw{heading: m[1]}
				continue
			} else if cur.heading == "" && len(parts) == 0 && titleHeading.MatchString(line) {
				continue
			}
		}
		cur.lines = append(cur.lines, line)
	}
	parts = append(parts, cur)

	var sections []Section
	for _, p := range parts {
		text := strings.Join(p.lines, "\n")
		stripped := stripPlaceholders(text)
		if p.heading == "" && strings.TrimSpace(stripped) == "" {
			continue
		}
		s := Section{Heading: p.heading, ID: "s-" + strings.Trim(nonWord.ReplaceAllString(strings.ToLower(p.heading), "-"), "-")}
		if emptyResidue.MatchString(stripped) {
			s.Empty = true
		} else if strings.EqualFold(p.heading, checks.CriteriaSection) {
			s.HTML = markResults(markCheckLines(r.Render(t, scriptLinkLine.ReplaceAllString(stripped, "${1}check: `#${2}`"))))
		} else {
			s.HTML = r.Render(t, stripped)
		}
		sections = append(sections, s)
	}
	return sections
}

func stripPlaceholders(text string) string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		cleaned := placeholderPattern.ReplaceAllString(line, "")
		if cleaned != line && emptyResidue.MatchString(cleaned) {
			continue
		}
		out = append(out, cleaned)
	}
	// A placeholder can span lines, as the template's Context placeholder does.
	joined := strings.Join(out, "\n")
	return multilinePlaceholder.ReplaceAllString(joined, "")
}

var multilinePlaceholder = regexp.MustCompile(`(?s)(^|\n)<[A-Z][^<>]*>(\n|$)`)

// Render renders Markdown to HTML after it rewrites wikilinks.
func (r *Renderer) Render(t *Tracker, markdown string) string {
	var buf bytes.Buffer
	if err := r.md.Convert([]byte(r.rewriteWikilinks(t, markdown)), &buf); err != nil {
		return "<pre>" + html.EscapeString(markdown) + "</pre>"
	}
	out := buf.String()
	out = strings.ReplaceAll(out, `<a href="#/issue/`, `<a class="wikilink wikilink-issue" href="#/issue/`)
	out = strings.ReplaceAll(out, `<a href="obsidian://`, `<a class="wikilink wikilink-note" href="obsidian://`)
	out = strings.ReplaceAll(out, `<table>`, `<div class="table-wrap"><table>`)
	out = strings.ReplaceAll(out, `</table>`, `</table></div>`)
	out = customTask.ReplaceAllStringFunc(out, func(m string) string {
		sub := customTask.FindStringSubmatch(m)
		title := map[string]string{"/": "In progress", "-": "Cancelled"}[sub[2]]
		return sub[1] + `<span class="task-box" data-task="` + sub[2] + `" title="` + title + `"></span> `
	})
	return renderCallouts(out)
}

// rewriteWikilinks turns each wikilink outside code into a Markdown link.
func (r *Renderer) rewriteWikilinks(t *Tracker, text string) string {
	lines := strings.Split(text, "\n")
	var f markdown.Fence
	for i, line := range lines {
		if f.InCode(line) {
			continue
		}
		lines[i] = outsideCode(line, func(s string) string {
			return wikilink.Pattern.ReplaceAllStringFunc(s, func(m string) string {
				return r.wikilink(t, m[2:len(m)-2])
			})
		})
	}
	return strings.Join(lines, "\n")
}

// outsideCode applies f to the parts of line that are not inside code spans.
func outsideCode(line string, f func(string) string) string {
	var b strings.Builder
	for {
		start := strings.IndexByte(line, '`')
		if start < 0 {
			b.WriteString(f(line))
			return b.String()
		}
		run := start
		for run < len(line) && line[run] == '`' {
			run++
		}
		ticks := line[start:run]
		end := strings.Index(line[run:], ticks)
		if end < 0 {
			b.WriteString(f(line))
			return b.String()
		}
		b.WriteString(f(line[:start]))
		b.WriteString(line[start : run+end+len(ticks)])
		line = line[run+end+len(ticks):]
	}
}

var markdownSpecial = strings.NewReplacer(`[`, `\[`, `]`, `\]`, `*`, `\*`, `_`, `\_`, "`", "\\`")

func (r *Renderer) wikilink(t *Tracker, inner string) string {
	ref, alias, hasAlias := strings.Cut(inner, "|")
	target, heading, _ := strings.Cut(ref, "#")
	target = strings.TrimSpace(target)
	if target == "" {
		return markdownSpecial.Replace(orDefault(alias, heading))
	}
	if issue := t.Resolve(target); issue != nil {
		text := issue.Title
		if hasAlias {
			text = alias
		}
		return fmt.Sprintf("[%s](#/issue/%s %q)", markdownSpecial.Replace(text), issue.Name, issue.Name+" · "+issue.State)
	}
	text := target
	if heading != "" {
		text += " › " + heading
	}
	if hasAlias {
		text = alias
	}
	file := target
	if heading != "" {
		file += "#" + heading
	}
	link := "obsidian://open?vault=" + url.QueryEscape(r.Vault) + "&file=" + url.QueryEscape(file)
	return fmt.Sprintf("[%s](<%s>)", markdownSpecial.Replace(text), link)
}

// customTask is a list item with a custom status of Tasks, which GFM renders as text: "[/]" in
// progress or "[-]" cancelled. Render shows it as a box, as Obsidian does.
var customTask = regexp.MustCompile(`(<li>\n?(?:<p>)?)\[([/-])\] `)

var calloutPattern = regexp.MustCompile(`<blockquote>\n<p>\[!([A-Za-z-]+)\][+-]?[ \t]*([^\n<]*)`)

// renderCallouts turns an Obsidian callout, "> [!note] Title", into a styled block.
func renderCallouts(out string) string {
	return calloutPattern.ReplaceAllStringFunc(out, func(m string) string {
		sub := calloutPattern.FindStringSubmatch(m)
		kind := strings.ToLower(sub[1])
		title := strings.TrimSpace(sub[2])
		if title == "" {
			title = strings.ToUpper(kind[:1]) + kind[1:]
		}
		return fmt.Sprintf(`<blockquote class="callout callout-%s"><p class="callout-title">%s</p><p>`, kind, title)
	})
}

// scriptLinkLine is a check line that links to a script. Sections makes the link a code span "#name"
// before it renders, so that markCheckLines can make it a link to the script.
var scriptLinkLine = regexp.MustCompile(`(?m)^(\s*)check:\s*\[\[#([a-z0-9][a-z0-9-]*)\]\]\s*$`)

// renderedCheckLine is a check line of a list item as goldmark renders it: after a soft break in a
// tight list, or as its own paragraph in a loose list.
var renderedCheckLine = regexp.MustCompile(`(?m)^(<p>)?check: (<code>[^<]*</code>)(</p>|</li>|$)`)

// markCheckLines gives each check line of the Acceptance criteria a class, so that it reads as the
// command that sisyphus run-checks runs, not as prose.
func markCheckLines(out string) string {
	return renderedCheckLine.ReplaceAllStringFunc(out, func(m string) string {
		sub := renderedCheckLine.FindStringSubmatch(m)
		code := sub[2]
		if name, ok := strings.CutPrefix(strings.TrimSuffix(strings.TrimPrefix(code, "<code>"), "</code>"), "#"); ok && checks.ValidScriptName(name) {
			return sub[1] + `<span class="check-line" title="sisyphus run-checks runs this script of the Checks section">check <button type="button" class="check-script" data-script="` + name + `">#` + name + `</button></span>` + sub[3]
		}
		return sub[1] + `<span class="check-line" title="sisyphus run-checks runs this command and ticks the item when it exits with 0">check ` + code + `</span>` + sub[3]
	})
}

// renderedResult is a result field of sisyphus run-checks in rendered HTML: [failed:: <date>],
// [last-run:: <date>], or the Tasks done date ✅ <date>.
var renderedResult = regexp.MustCompile(`\[(failed|last-run):: (\d{4}-\d{2}-\d{2})\]|✅\x{FE0F}? (\d{4}-\d{2}-\d{2})`)

var renderedCode = regexp.MustCompile(`(?s)<code>.*?</code>`)

// markResults shows the result fields of the criteria as labels. A field in code stays text.
func markResults(out string) string {
	label := func(m string) string {
		sub := renderedResult.FindStringSubmatch(m)
		switch sub[1] {
		case "failed":
			return `<span class="result result-failed" title="The check fails since this date">failing since ` + sub[2] + `</span>`
		case "last-run":
			return `<span class="result result-run" title="sisyphus run-checks last ran the check on this date">last run ` + sub[2] + `</span>`
		}
		return `<span class="result result-done" title="✅ Done, or passing since this date">✓ ` + sub[3] + `</span>`
	}
	var b strings.Builder
	last := 0
	for _, span := range renderedCode.FindAllStringIndex(out, -1) {
		b.WriteString(renderedResult.ReplaceAllStringFunc(out[last:span[0]], label))
		b.WriteString(out[span[0]:span[1]])
		last = span[1]
	}
	b.WriteString(renderedResult.ReplaceAllStringFunc(out[last:], label))
	return b.String()
}
