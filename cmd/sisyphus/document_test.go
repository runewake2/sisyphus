package main

import (
	"strings"
	"testing"

	"github.com/runewake2/sisyphus/internal/markdown"
)

func TestCommandsReadAndKeepAByteOrderMark(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "bom-issue-test")
	r.write("issues/open/bom-issue-test.md", markdown.UTF8BOM+r.read("issues/open/bom-issue-test.md"))

	contains(t, r.mustRun("show", "bom-issue-test").output, "Bom issue test")
	r.mustRun("update", "bom-issue-test", "in-progress", "--bookmark", "ai/bom")
	equal(t, "", r.mustRun("lint").error)

	content := r.read("issues/in-progress/bom-issue-test.md")
	isTrue(t, strings.HasPrefix(content, markdown.UTF8BOM+"---\n"), "the file keeps its byte order mark")
	equal(t, "in-progress", r.frontmatter("issues/in-progress/bom-issue-test.md").Get("state"))
}

func TestLinksFindAHeadingOnTheFirstLineAfterAByteOrderMark(t *testing.T) {
	r := newTestRepo(t)
	r.write("design/bom-doc.md", markdown.UTF8BOM+"# First Heading\n")
	r.write("design/notes.md", "See [[bom-doc#First Heading]].\n")

	equal(t, 0, r.run("lint").exit)
}

func TestAnUpdateKeepsCRLFLineEndings(t *testing.T) {
	r := newTestRepo(t)
	r.mustRun("new", "crlf-issue-test")
	r.write("issues/open/crlf-issue-test.md", strings.ReplaceAll(r.read("issues/open/crlf-issue-test.md"), "\n", "\r\n"))

	r.mustRun("update", "crlf-issue-test", "--priority", "high")

	content := r.read("issues/open/crlf-issue-test.md")
	equal(t, strings.Count(content, "\n"), strings.Count(content, "\r\n"))
	equal(t, "high", r.frontmatter("issues/open/crlf-issue-test.md").Get("priority"))
}

func TestANewIssueTakesTheLineEndingsOfTheTemplate(t *testing.T) {
	r := newTestRepo(t)
	r.write("issues/TEMPLATE.md", strings.ReplaceAll(r.read("issues/TEMPLATE.md"), "\n", "\r\n"))

	r.mustRun("new", "crlf-issue-test")

	content := r.read("issues/open/crlf-issue-test.md")
	equal(t, strings.Count(content, "\n"), strings.Count(content, "\r\n"))
}
