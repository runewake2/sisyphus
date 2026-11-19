package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// criteriaSection is the heading of the section whose checkbox items can carry a check.
const criteriaSection = "Acceptance criteria"

// checkDirKey is the metadata key that sets the working directory of the checks of an issue.
const checkDirKey = "check-dir"

// defaultCheckTimeout is the time limit of one check.
const defaultCheckTimeout = 5 * time.Minute

// outputTailLines is the number of lines at the end of the output of a failed check that run-checks
// reports.
const outputTailLines = 20

var (
	criterionPattern = regexp.MustCompile(`^(\s*)[-*+] \[([ xX])\](?:\s+(.*))?$`)
	checkLinePattern = regexp.MustCompile(`^(\s*)check:(.*)$`)
)

// criterion is one checkbox item of the Acceptance criteria section. line and checkLine are indexes
// in the body; checkLine is -1 when the item has no check.
type criterion struct {
	line      int
	text      string
	done      bool
	command   string
	checkLine int
}

// criteriaProblem is a check line that run-checks cannot use. line is an index in the body.
type criteriaProblem struct {
	line    int
	problem string
}

// parseCriteria returns the checkbox items of the Acceptance criteria section of body, each with its
// check, and the check lines that are not valid. A check line is "check: `<command>`", indented
// below its item.
func parseCriteria(body []string) ([]criterion, []criteriaProblem) {
	start, end, ok := sectionBounds(body, criteriaSection)
	if !ok {
		return nil, nil
	}
	section := body[start+1 : end]
	var criteria []criterion
	var problems []criteriaProblem
	current, currentIndent := -1, 0
	for _, i := range outsideCodeFences(section) {
		line, index := section[i], start+1+i
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if match := criterionPattern.FindStringSubmatch(line); match != nil {
			criteria = append(criteria, criterion{line: index, text: strings.TrimSpace(match[3]), done: match[2] != " ", checkLine: -1})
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
			problems = append(problems, criteriaProblem{index, "the check: line is not indented below a checkbox item such as \"- [ ] <condition>\""})
		case criteria[current].checkLine >= 0:
			problems = append(problems, criteriaProblem{index, "the criterion has more than one check: line"})
		default:
			command, err := codeSpan(strings.TrimSpace(match[2]))
			if err != nil {
				problems = append(problems, criteriaProblem{index, "the check: line " + err.Error()})
				continue
			}
			criteria[current].command, criteria[current].checkLine = command, index
		}
	}
	return criteria, problems
}

// codeSpan returns the content of text when text is exactly one Markdown code span. A command that
// holds a backtick goes in a span with a longer run of backticks, as in CommonMark.
func codeSpan(text string) (string, error) {
	fence := len(text) - len(strings.TrimLeft(text, "`"))
	if fence == 0 {
		return "", errors.New("has no command in backticks, for example check: `go test ./...`")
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

// setDone sets the checkbox of the item at body[line] to done.
func setDone(body []string, line int, done bool) {
	match := criterionPattern.FindStringSubmatchIndex(body[line])
	if match == nil {
		return
	}
	mark := " "
	if done {
		mark = "x"
	}
	body[line] = body[line][:match[4]] + mark + body[line][match[5]:]
}

// checkResult is the result of one check. Status is pass, fail, timeout, or not-run (with --list).
// Done is the state of the checkbox before the run.
type checkResult struct {
	Criterion  string `json:"criterion"`
	Command    string `json:"command"`
	Line       int    `json:"line"`
	Done       bool   `json:"done"`
	Status     string `json:"status"`
	ExitCode   int    `json:"exit-code,omitempty"`
	DurationMS int64  `json:"duration-ms,omitempty"`
	Output     string `json:"output,omitempty"`
}

// checksReport is the result of run-checks. Manual is the number of criteria without a check.
// Changed is the number of checkboxes that run-checks set, or would set with --dry-run.
type checksReport struct {
	Name    string        `json:"name"`
	Path    string        `json:"path"`
	Dir     string        `json:"dir"`
	Passed  int           `json:"passed"`
	Failed  int           `json:"failed"`
	Manual  int           `json:"manual"`
	Changed int           `json:"changed"`
	Written bool          `json:"written"`
	Checks  []checkResult `json:"checks"`
}

type runChecksOptions struct {
	dir     string
	timeout time.Duration
	list    bool
	dryRun  bool
}

// runChecks runs every check of the issue reference in order, and sets each checkbox to the result
// of its check. It holds the lock of the repo only to write, because a check can run for minutes.
func runChecks(ctx context.Context, root, reference string, o runChecksOptions, progress io.Writer) (checksReport, error) {
	x := loadIndex(root)
	name, issue, doc, err := x.load(reference)
	if err != nil {
		return checksReport{}, err
	}
	criteria, problems := parseCriteria(doc.body)
	if len(problems) > 0 {
		p := problems[0]
		return checksReport{}, fmt.Errorf("%s:%d: %s. Fix the line, then run the checks again.", relative(root, issue.path), fileLine(doc, p.line), p.problem)
	}
	report := checksReport{Name: name, Path: relative(root, issue.path), Checks: []checkResult{}}
	report.Dir, err = checkDir(root, o.dir, parseMetadata(doc.get("metadata")))
	if err != nil {
		return checksReport{}, err
	}
	for _, c := range criteria {
		if c.command == "" {
			report.Manual++
			continue
		}
		result := checkResult{Criterion: c.text, Command: c.command, Line: fileLine(doc, c.line), Done: c.done, Status: "not-run"}
		if !o.list {
			fmt.Fprintf(progress, "$ %s\n", c.command)
			runCheck(ctx, report.Dir, o.timeout, &result)
			if ctx.Err() != nil {
				return checksReport{}, errors.New("The checks were interrupted. No checkbox changed.")
			}
			if result.Status == "pass" {
				report.Passed++
			} else {
				report.Failed++
			}
			if (result.Status == "pass") != c.done {
				report.Changed++
			}
		}
		report.Checks = append(report.Checks, result)
	}
	if o.list || o.dryRun || report.Changed == 0 {
		return report, nil
	}
	report.Path, err = writeCheckResults(root, name, report.Checks)
	report.Written = err == nil
	return report, err
}

// writeCheckResults sets the checkboxes of the issue to the results, under the lock of the repo. The
// issue is read again, because another command can change it while the checks run. The nth result
// with a command goes to the nth criterion with the same command.
func writeCheckResults(root, name string, results []checkResult) (string, error) {
	unlock, err := lockIssues(root)
	if err != nil {
		return "", err
	}
	defer unlock()
	_, issue, doc, err := loadIndex(root).load(name)
	if err != nil {
		return "", err
	}
	criteria, _ := parseCriteria(doc.body)
	used := map[int]bool{}
	for _, result := range results {
		for i, c := range criteria {
			if used[i] || c.command != result.Command {
				continue
			}
			used[i] = true
			setDone(doc.body, c.line, result.Status == "pass")
			break
		}
	}
	if err := doc.save(issue.path); err != nil {
		return "", err
	}
	return relative(root, issue.path), nil
}

// checkDir returns the working directory of the checks: --dir relative to the working directory of
// sisyphus, else the check-dir metadata relative to the repo root, else the repo root.
func checkDir(root, flag string, metadata map[string]string) (string, error) {
	dir, source := root, "the repo root"
	switch {
	case flag != "":
		abs, err := filepath.Abs(flag)
		if err != nil {
			return "", err
		}
		dir, source = abs, "--dir"
	case metadata[checkDirKey] != "":
		value := metadata[checkDirKey]
		if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(value, "~/") {
			value = filepath.Join(home, value[2:])
		}
		dir, source = resolveFrom(root, value), "the metadata "+checkDirKey
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", fmt.Errorf("The directory %s of %s does not exist.", dir, source)
	}
	return dir, nil
}

// runCheck runs result.Command with sh -c in dir, and records its status, exit code, duration, and,
// when it fails, the end of its output.
func runCheck(ctx context.Context, dir string, timeout time.Duration, result *checkResult) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", result.Command)
	cmd.Dir = dir
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	stopProcessGroup(cmd)
	cmd.WaitDelay = time.Second
	started := time.Now()
	err := cmd.Run()
	result.DurationMS = time.Since(started).Milliseconds()
	var exit *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.Status = "timeout"
		result.ExitCode = -1
	case err == nil:
		result.Status = "pass"
		return
	case errors.As(err, &exit):
		result.Status = "fail"
		result.ExitCode = exit.ExitCode()
	default:
		result.Status = "fail"
		result.ExitCode = -1
		fmt.Fprintf(&output, "%s\n", err)
	}
	result.Output = tail(output.String(), outputTailLines)
}

// tail returns the last n lines of text.
func tail(text string, n int) string {
	lines := splitLines(strings.TrimRight(text, "\n"))
	if len(lines) > n {
		lines = append([]string{fmt.Sprintf("… %d lines left out", len(lines)-n)}, lines[len(lines)-n:]...)
	}
	return strings.Join(lines, "\n")
}

// fileLine returns the line number in the file of the body line at index.
func fileLine(doc *document, index int) int {
	return len(doc.front) + 2 + index + 1
}

// interruptible returns a context that an interrupt or a SIGTERM cancels. A check runs in its own
// process group, which does not get the Ctrl-C of the terminal, so the cancel stops it.
func interruptible() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func runChecksCommand(findRoot func() (string, error)) *cobra.Command {
	var o runChecksOptions
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "run-checks <name>",
		Short: "Run the checks of an issue, and tick the criteria that pass.",
		Long: "Run the check of each item of the Acceptance criteria section of an issue, in order, and set " +
			"each checkbox to the result: [x] for a pass, [ ] for a failure. A check is a line " +
			"\"check: `<command>`\" indented below its item. sisyphus runs the command with sh -c, and exit " +
			"code 0 is a pass. A criterion without a check does not change.\n\n" +
			"A check runs any command that the issue file holds. Read the checks with --list before you run " +
			"the checks of an issue that you did not write.\n\n" +
			"The checks run in --dir, else in the directory of the metadata key " + checkDirKey + " (relative " +
			"to the repo root), else in the repo root. The lock of the repo is not held while the checks run. " +
			"The exit code is 1 when a check fails.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if o.timeout <= 0 {
				return errors.New("--timeout must be more than 0, for example 10m.")
			}
			root, err := findRoot()
			if err != nil {
				return err
			}
			ctx, stop := interruptible()
			defer stop()
			report, err := runChecks(ctx, root, args[0], o, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if asJSON {
				encoder := json.NewEncoder(out)
				encoder.SetEscapeHTML(false)
				encoder.SetIndent("", "  ")
				if err := encoder.Encode(report); err != nil {
					return err
				}
			} else {
				writeChecksText(out, report, o)
			}
			if report.Failed > 0 {
				return fmt.Errorf("%d of %d %s failed.", report.Failed, len(report.Checks), plural(len(report.Checks), "check", "checks"))
			}
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&o.dir, "dir", "", "The directory to run the checks in. Default: the "+checkDirKey+" metadata of the issue, else the repo root.")
	flags.DurationVar(&o.timeout, "timeout", defaultCheckTimeout, "The time limit of one check. A check that runs longer is stopped and fails.")
	flags.BoolVar(&o.list, "list", false, "Print the checks and run nothing.")
	flags.BoolVar(&o.dryRun, "dry-run", false, "Run the checks, and change no checkbox.")
	flags.BoolVar(&asJSON, "json", false, "Print the result as JSON.")
	cmd.MarkFlagsMutuallyExclusive("list", "dry-run")
	return cmd
}

// writeChecksText prints one line for each check, the end of the output of each failed check, and a
// summary.
func writeChecksText(out io.Writer, report checksReport, o runChecksOptions) {
	for _, c := range report.Checks {
		if o.list {
			mark := " "
			if c.Done {
				mark = "x"
			}
			fmt.Fprintf(out, "[%s] %s\n    check: %s\n", mark, c.Criterion, c.Command)
			continue
		}
		fmt.Fprintf(out, "%-7s %6s  %s\n", c.Status, (time.Duration(c.DurationMS) * time.Millisecond).Round(100*time.Millisecond), c.Command)
		if c.Status == "fail" {
			fmt.Fprintf(out, "        exit code %d\n", c.ExitCode)
		}
		for _, line := range splitLines(c.Output) {
			fmt.Fprintf(out, "        %s\n", line)
		}
	}
	n := len(report.Checks)
	manual := ""
	if report.Manual > 0 {
		manual = fmt.Sprintf(" %d %s no check.", report.Manual, plural(report.Manual, "criterion has", "criteria have"))
	}
	switch {
	case n == 0:
		fmt.Fprintf(out, "%s has no checks.%s\n", report.Name, manual)
	case o.list:
		fmt.Fprintf(out, "%d %s in %s.%s\n", n, plural(n, "check", "checks"), report.Path, manual)
	default:
		changes := "No checkbox changed."
		switch {
		case o.dryRun && report.Changed > 0:
			changes = fmt.Sprintf("%d %s would change, but --dry-run changed nothing.", report.Changed, plural(report.Changed, "checkbox", "checkboxes"))
		case report.Written:
			changes = fmt.Sprintf("%d %s changed in %s.", report.Changed, plural(report.Changed, "checkbox", "checkboxes"), report.Path)
		}
		fmt.Fprintf(out, "%d %s: %d passed, %d failed.%s %s\n", n, plural(n, "check", "checks"), report.Passed, report.Failed, manual, changes)
	}
}
