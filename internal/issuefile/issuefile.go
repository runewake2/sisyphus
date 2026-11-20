// Package issuefile reads and writes a Markdown file with YAML frontmatter, as sisyphus does for an
// issue. It edits the frontmatter line by line, so that a write keeps each line that it does not change.
package issuefile

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/runewake2/sisyphus/internal/markdown"
)

// Document is a Markdown file with YAML frontmatter. Frontmatter is edited line by line, so that inline comments stay.
// bom is true for a file that starts with a UTF-8 byte order mark, and crlf for a file whose first
// line ends with CRLF; Render writes both back, so that a change touches only the lines it must.
// headerOnly is true for a Document that LoadHeader read only up to the end of its frontmatter: its
// body is empty, and Save refuses it, so that a partial read can never become a partial file.
type Document struct {
	Front      []string
	Body       []string
	bom        bool
	crlf       bool
	headerOnly bool
}

// Field is one frontmatter line split into its parts: "key: value  # comment".
type Field struct {
	Key, Value, Comment string
}

// ParseField splits a frontmatter line into its key, its value, and its inline comment, without a
// regular expression, because a command can parse every line of thousands of issues. ok is false when the
// line does not start with a key of letters, "_", and "-", and a colon. A double-quoted value (with
// backslash escapes) or a single-quoted value counts only when nothing but spaces and a comment
// follows it; otherwise the value is the text up to the first "#", without trailing spaces. It gives
// the same result as the pattern ^([A-Za-z_-]+):\s*("(?:[^"\\]|\\.)*"|'[^']*'|[^#]*?)\s*(#.*)?$.
func ParseField(line string) (Field, bool) {
	colon := strings.IndexByte(line, ':')
	if colon <= 0 {
		return Field{}, false
	}
	key := line[:colon]
	for i := 0; i < len(key); i++ {
		if c := key[i]; !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c == '-') {
			return Field{}, false
		}
	}
	rest := strings.TrimLeft(line[colon+1:], asciiSpace)
	if end := quotedEnd(rest); end > 0 {
		after := strings.TrimLeft(rest[end:], asciiSpace)
		if after == "" || after[0] == '#' {
			return Field{Key: key, Value: rest[:end], Comment: after}, true
		}
	}
	if hash := strings.IndexByte(rest, '#'); hash >= 0 {
		return Field{Key: key, Value: strings.TrimRight(rest[:hash], asciiSpace), Comment: rest[hash:]}, true
	}
	return Field{Key: key, Value: strings.TrimRight(rest, asciiSpace)}, true
}

// asciiSpace is the whitespace that frontmatter parsing skips, the same as \s in Go's regexp.
const asciiSpace = " \t\n\f\r"

// quotedEnd returns the length of the quoted string at the start of text, with its quotes, or 0 when
// text does not start with a complete double-quoted or single-quoted string.
func quotedEnd(text string) int {
	if text == "" {
		return 0
	}
	switch text[0] {
	case '"':
		for i := 1; i < len(text); i++ {
			switch text[i] {
			case '\\':
				if i+1 >= len(text) || text[i+1] == '\n' {
					return 0
				}
				i++
			case '"':
				return i + 1
			}
		}
	case '\'':
		if i := strings.IndexByte(text[1:], '\''); i >= 0 {
			return i + 2
		}
	}
	return 0
}

func Parse(content string) (*Document, error) {
	bom := strings.HasPrefix(content, markdown.UTF8BOM)
	firstEnd := strings.IndexByte(content, '\n')
	crlf := firstEnd > 0 && content[firstEnd-1] == '\r'
	lines := markdown.SplitLines(strings.TrimPrefix(content, markdown.UTF8BOM))
	if len(lines) == 0 || lines[0] != "---" {
		return nil, errors.New("The file does not start with YAML frontmatter ('---').")
	}
	end := slices.Index(lines[1:], "---") + 1
	if end == 0 {
		return nil, errors.New("The YAML frontmatter has no closing '---'.")
	}
	// The capacity limit makes an append to front copy, so it cannot overwrite body.
	return &Document{Front: lines[1:end:end], Body: lines[end+1:], bom: bom, crlf: crlf}, nil
}

func Load(path string) (*Document, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(content))
}

// Quote returns a JSON string, which is also a valid YAML double-quoted string.
func Quote(value string) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
	return strings.TrimSuffix(buffer.String(), "\n")
}

// Lines returns every line of the file of a full document, as markdown.SplitLines gives them: the frontmatter
// between its "---" Lines, then the body.
func (d *Document) Lines() []string {
	return slices.Concat([]string{"---"}, d.Front, []string{"---"}, d.Body)
}

func (d *Document) Render() string {
	all := append([]string{"---"}, d.Front...)
	all = append(all, "---")
	all = append(all, d.Body...)
	newline := "\n"
	if d.crlf {
		newline = "\r\n"
	}
	text := strings.Join(all, newline) + newline
	if d.bom {
		text = markdown.UTF8BOM + text
	}
	return text
}

func (d *Document) Save(path string) error {
	if d.headerOnly {
		return fmt.Errorf("internal error: %s was read without its body and cannot be written", path)
	}
	return WriteFileAtomically(path, []byte(d.Render()))
}

// HeaderOnly reports whether LoadHeader read the document: its body is empty, and Save refuses it.
func (d *Document) HeaderOnly() bool {
	return d.headerOnly
}

// LoadHeader reads a file only up to the line that closes its frontmatter, for a command that does not
// need the body. A file without frontmatter gives the same error as Load.
func LoadHeader(path string) (*Document, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	var header strings.Builder
	for delimiters := 0; delimiters < 2; {
		line, err := reader.ReadString('\n')
		header.WriteString(line)
		trimmed := strings.TrimRight(line, "\r\n")
		if header.Len() == len(line) {
			trimmed = strings.TrimPrefix(trimmed, markdown.UTF8BOM)
		}
		if trimmed == "---" {
			delimiters++
		} else if delimiters == 0 {
			break // not frontmatter: parseDocument gives the error
		}
		if err != nil {
			break
		}
	}
	doc, err := Parse(header.String())
	if err != nil {
		return nil, err
	}
	doc.headerOnly = true
	return doc, nil
}

func (d *Document) Get(key string) string {
	for _, line := range d.Front {
		if !strings.HasPrefix(line, key+":") {
			continue
		}
		f, ok := ParseField(line)
		if !ok {
			return ""
		}
		return Unquote(f.Value)
	}
	return ""
}

// Unquote reverses quote: it unwraps a double- or single-quoted frontmatter value, or returns value
// unchanged if it is not quoted. An invalid double-quoted value becomes "", as Get does.
func Unquote(value string) string {
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		var unquoted string
		if json.Unmarshal([]byte(value), &unquoted) != nil {
			return ""
		}
		return unquoted
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return value[1 : len(value)-1]
	}
	return value
}

func (d *Document) Set(key, value string) {
	prefix := key + ":"
	replacement := prefix
	if value != "" {
		replacement = prefix + " " + value
	}
	for i, line := range d.Front {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		comment := ""
		if f, ok := ParseField(line); ok {
			comment = f.Comment
		}
		if comment == "" {
			d.Front[i] = replacement
			return
		}
		column := utf8.RuneCountInString(line) - utf8.RuneCountInString(comment)
		padding := max(column-utf8.RuneCountInString(replacement), 1)
		d.Front[i] = replacement + strings.Repeat(" ", padding) + comment
		return
	}
	// A field that the frontmatter does not have is added only to set a value, so that a template
	// without an optional field (for example bookmark) keeps working, and clearing it adds nothing.
	if value != "" {
		d.Front = append(d.Front, replacement)
	}
}

// ParseMetadata reads a frontmatter value like `{session-id: "abc123", note: "a, b"}` into a map. It
// splits the map only on commas outside quotes, so that a quoted value can hold commas, colons, and
// escaped quotes: what formatMetadata writes, ParseMetadata reads back the same.
func ParseMetadata(value string) map[string]string {
	value = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(value), "{"), "}")
	m := map[string]string{}
	for _, item := range splitOutsideQuotes(value, ',') {
		key, val, ok := strings.Cut(item, ":")
		if !ok {
			continue
		}
		if key = strings.TrimSpace(key); key != "" {
			m[key] = Unquote(strings.TrimSpace(val))
		}
	}
	return m
}

// splitOutsideQuotes splits text on each separator that is not inside a double-quoted string (with
// backslash escapes) or a single-quoted string.
func splitOutsideQuotes(text string, separator rune) []string {
	var parts []string
	var quote rune
	escaped := false
	start := 0
	for i, r := range text {
		switch {
		case escaped:
			escaped = false
		case quote == '"' && r == '\\':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == separator:
			parts = append(parts, text[start:i])
			start = i + utf8.RuneLen(r)
		}
	}
	return append(parts, text[start:])
}

// FormatMetadata writes a map back as a frontmatter value, with keys sorted for a deterministic diff.
func FormatMetadata(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	items := make([]string, len(keys))
	for i, k := range keys {
		items[i] = k + ": " + Quote(m[k])
	}
	return "{" + strings.Join(items, ", ") + "}"
}

// ParseList reads a frontmatter value such as "[a, b]" into its items. An empty or missing value is an empty list.
func ParseList(value string) []string {
	value = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(value), "["), "]")
	var items []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

func FormatList(items []string) string {
	return "[" + strings.Join(items, ", ") + "]"
}

// WriteFileAtomically writes data to a temporary file in the directory of path, then renames it to
// path, so that a command that reads path at the same time sees the old file or the new file, never a
// part of one.
func WriteFileAtomically(path string, data []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // nothing to remove after the rename
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.Chmod(temp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
