package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/issues"
)

// warnIssueProblems writes one warning for an issue file that has problems, or that sisyphus cannot
// read at all. warnings can be nil, which means no warnings.
func warnIssueProblems(x *issues.Index, issue issues.File, doc *issuefile.Document, err error, warnings io.Writer) {
	if warnings == nil {
		return
	}
	path := relative(x.Root, issue.Path)
	if err != nil {
		warn(warnings, fmt.Sprintf("%s cannot be read: %s", path, err))
		return
	}
	if problems := issues.Problems(issue, doc); len(problems) > 0 {
		warn(warnings, fmt.Sprintf("%s: %s. Fix the file by hand.", path, strings.Join(problems, "; ")))
	}
}
