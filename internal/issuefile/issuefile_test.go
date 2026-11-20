package issuefile

import (
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

// fieldReference is the regular expression that parseField replaced. The test keeps it as the
// definition of the expected result.
var fieldReference = regexp.MustCompile(`^([A-Za-z_-]+):\s*("(?:[^"\\]|\\.)*"|'[^']*'|[^#]*?)\s*(#.*)?$`)

func checkParseField(t *testing.T, line string) {
	t.Helper()
	got, ok := ParseField(line)
	match := fieldReference.FindStringSubmatch(line)
	if (match != nil) != ok {
		t.Fatalf("%q: parseField ok=%v, regexp matched=%v", line, ok, match != nil)
	}
	if match != nil && (got.Key != match[1] || got.Value != match[2] || got.Comment != match[3]) {
		t.Fatalf("%q: parseField %#v, regexp key=%q value=%q comment=%q", line, got, match[1], match[2], match[3])
	}
}

func TestParseFieldMatchesTheRegexpOnTheTemplate(t *testing.T) {
	template, err := os.ReadFile(filepath.Join("..", "..", "cmd", "sisyphus", "kit", "issues", "TEMPLATE.md.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Parse(string(template))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range doc.Front {
		checkParseField(t, line)
	}
}

func TestParseFieldMatchesTheRegexpOnRandomLines(t *testing.T) {
	pieces := []string{"title", "depends-on", "Key_9", "x", ":", " ", "\t", "\f", "\"", "'", "\\", "\\\"", "#", " # c",
		"[[a]]", "[", "]", "{", "}", "a, b", "é", "日本", "\"x\"", "'y'", "\"a\\\"b\"", "value", "  ", "\r", "-"}
	random := rand.New(rand.NewSource(1))
	for i := 0; i < 200000; i++ {
		var b strings.Builder
		if random.Intn(4) > 0 {
			b.WriteString([]string{"title", "state", "depends-on", "meta_data", "x"}[random.Intn(5)])
			b.WriteString(":")
		}
		for n := random.Intn(8); n > 0; n-- {
			b.WriteString(pieces[random.Intn(len(pieces))])
		}
		checkParseField(t, b.String())
	}
}

func TestParseFieldOnKnownLines(t *testing.T) {
	for _, line := range []string{
		`title: "Fix: colon \"quotes\" #hash"`,
		`title: "a" junk # comment`,
		`title: 'single # not a comment'  # comment`,
		`tags: [bug, ui] # Built-in: bug, feature.`,
		`metadata: {note: "x, y"}`,
		`owner:                 # The person`,
		`depends-on: []           # Optional.`,
		`bad key: value`,
		`: value`,
		`title: "unterminated`,
		`title: "ends with backslash\`,
	} {
		checkParseField(t, line)
	}
}

func TestLoadHeaderReadsTheSameFrontmatterAsLoad(t *testing.T) {
	plain := "---\ntitle: \"Fix the login bug\"\ntags: [bug]\n---\n\n# Fix the login bug\n\n## Summary\n\nText.\n"
	dir := t.TempDir()
	for name, content := range map[string]string{
		"plain.md":    plain,
		"crlf-bom.md": markdown.UTF8BOM + strings.ReplaceAll(plain, "\n", "\r\n"),
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		full, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		header, err := LoadHeader(path)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(full.Front, header.Front) || full.bom != header.bom || full.crlf != header.crlf {
			t.Errorf("%s: the header %+v is not the frontmatter of %+v", name, header, full)
		}
		if len(header.Body) != 0 || !header.HeaderOnly() {
			t.Errorf("%s: the header has a body", name)
		}
		if header.Save(path) == nil {
			t.Errorf("%s: a header was saved", name)
		}
		if full.Render() != content {
			t.Errorf("%s: Render changed the file", name)
		}
	}
}

func TestLoadHeaderGivesTheSameErrorsAsLoad(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{"no-frontmatter.md": "# Title\n", "unclosed.md": "---\ntitle: x\n"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		_, fullErr := Load(path)
		_, headerErr := LoadHeader(path)
		if fullErr == nil || headerErr == nil || fullErr.Error() != headerErr.Error() {
			t.Errorf("%s: Load gives %v, LoadHeader gives %v", name, fullErr, headerErr)
		}
	}
}
