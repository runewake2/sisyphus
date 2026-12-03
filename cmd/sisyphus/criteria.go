package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/runewake2/sisyphus/internal/checks"
)

// warnUnmetCriteria warns about each acceptance criterion of a closing issue that is not ticked. It
// reads only the checkboxes and the result fields, because a run of the checks can take minutes.
// The numbers are the numbers of run-checks --list and --criterion.
func warnUnmetCriteria(body []string, name string, warnings io.Writer) {
	criteria, _ := checks.ParseCriteria(body)
	var unmetChecks, manual []string
	for i, c := range criteria {
		if c.Done || c.Cancelled() || isTemplateItem(c.Text) {
			continue
		}
		number := strconv.Itoa(i + 1)
		switch {
		case c.Key() == "":
			manual = append(manual, number)
		case c.Results.FailingSince != "":
			unmetChecks = append(unmetChecks, fmt.Sprintf("%s (failed since %s)", number, c.Results.FailingSince))
		default:
			unmetChecks = append(unmetChecks, number+" (not ticked)")
		}
	}
	if len(unmetChecks) > 0 {
		warn(warnings, fmt.Sprintf("Issue '%s' is closing, but the checks of these acceptance criteria do not pass: %s. Run them with: sisyphus run-checks %s", name, strings.Join(unmetChecks, ", "), name))
	}
	if len(manual) > 0 {
		warn(warnings, fmt.Sprintf("Issue '%s' is closing, but these acceptance criteria without a check are not ticked: %s. Tick each criterion that holds, or cancel it with [-].", name, strings.Join(manual, ", ")))
	}
}

// isTemplateItem reports whether the text of a criterion is a placeholder of the template, for
// example "<Condition>".
func isTemplateItem(text string) bool {
	return strings.HasPrefix(text, "<") && strings.HasSuffix(text, ">")
}
