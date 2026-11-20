// Package markdown reads the structure of Markdown files as sisyphus and Obsidian do: lines, fenced
// code blocks, headings, and sections.
package markdown

import (
	"regexp"
	"strings"
)

// HeadingPattern matches an ATX heading line. Its group 1 is the text of the heading.
var HeadingPattern = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*\s*$`)

// UTF8BOM is the UTF-8 byte order mark that some editors write at the start of a file.
const UTF8BOM = "\ufeff"

// SplitLines splits content into lines, without a leading byte order mark.
func SplitLines(content string) []string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(content, UTF8BOM), "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func Headings(lines []string) []string {
	var result []string
	for _, index := range OutsideCodeFences(lines) {
		if match := HeadingPattern.FindStringSubmatch(lines[index]); match != nil {
			result = append(result, match[1])
		}
	}
	return result
}

// SectionBounds finds the line range of the section named heading (matched case-insensitively, the
// same way a wikilink's #heading is matched): start is the heading line's index, end is the index of
// the next heading at the same or a shallower level, or len(lines). ok is false when no heading matches.
func SectionBounds(lines []string, heading string) (start, end int, ok bool) {
	end = len(lines)
	var level int
	for _, index := range OutsideCodeFences(lines) {
		match := HeadingPattern.FindStringSubmatch(lines[index])
		if match == nil {
			continue
		}
		if !ok {
			if strings.EqualFold(match[1], heading) {
				start, level, ok = index, HeadingLevel(lines[index]), true
			}
			continue
		}
		if HeadingLevel(lines[index]) <= level {
			return start, index, true
		}
	}
	return start, end, ok
}

// Section returns the lines of the section named heading, from just after the heading line to just
// before the next heading at the same or a shallower level, or the end of lines. ok is false when no
// heading matches.
func Section(lines []string, heading string) (section []string, ok bool) {
	start, end, ok := SectionBounds(lines, heading)
	if !ok {
		return nil, false
	}
	return lines[start+1 : end], true
}

// ReplaceSection returns lines with the section named heading replaced by replacement, keeping the
// heading line itself and the blank line before and after the section. ok is false when no heading
// matches, in which case lines is returned unchanged.
func ReplaceSection(lines []string, heading string, replacement []string) (result []string, ok bool) {
	start, end, ok := SectionBounds(lines, heading)
	if !ok {
		return lines, false
	}
	result = append(result, lines[:start+1]...)
	result = append(result, "")
	result = append(result, replacement...)
	result = append(result, "")
	result = append(result, lines[end:]...)
	return result, true
}

// HeadingLevel counts the leading '#' characters of a heading line, for example 2 for "## Summary".
func HeadingLevel(line string) int {
	return len(line) - len(strings.TrimLeft(line, "#"))
}

func OutsideCodeFences(lines []string) []int {
	var result []int
	var f Fence
	for i, line := range lines {
		if !f.InCode(line) {
			result = append(result, i)
		}
	}
	return result
}

// fence follows the fenced code blocks of Markdown as CommonMark does. A block opens with a line of
// three or more backticks or tildes. It closes only with a line of the same character, at least as
// long, and nothing else, so that a block can hold a shorter fence, for example in a check script.
type Fence struct {
	char   byte
	length int
}

// inCode reads the next line, and reports whether the line is a fence line or is inside a block.
func (f *Fence) InCode(line string) bool {
	trimmed := strings.TrimSpace(line)
	char, n := fenceRun(trimmed)
	if f.length == 0 {
		// The info string of a backtick fence cannot hold a backtick; such a line is inline code.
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

// open reports whether a block that a fence line opened is not closed yet.
func (f *Fence) Open() bool {
	return f.length > 0
}

// fenceRun returns the character and the length of the run of backticks or tildes at the start of
// text, or 0 when text does not start with one.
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
