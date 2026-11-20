package main

import "github.com/runewake2/sisyphus/internal/issuefile"

func loadDocument(path string) (*issuefile.Document, error) {
	trace(path)
	return issuefile.Load(path)
}

// loadHeader reads a file only up to the line that closes its frontmatter, for a command that does not
// need the body.
func loadHeader(path string) (*issuefile.Document, error) {
	trace(path)
	return issuefile.LoadHeader(path)
}
