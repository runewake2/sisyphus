package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/runewake2/sisyphus/internal/checks"
	"github.com/runewake2/sisyphus/internal/issuefile"
	"github.com/runewake2/sisyphus/internal/markdown"
	"github.com/spf13/cobra"
)

// checkDirKey is the metadata key that sets the working directory of the checks of an issue.
const checkDirKey = "check-dir"

// defaultCheckTimeout is the time limit of one check.
const defaultCheckTimeout = 5 * time.Minute

// outputTailLines is the number of lines at the end of the output of a failed check that run-checks
// reports.
const outputTailLines = 20

// interpreters maps the language of the fence of a check script to the commands that can run the
// script file, in order of preference. A check command runs with the interpreter of sh.
var interpreters = map[string][][]string{
	"sh": {{"sh"}}, "bash": {{"bash"}}, "nu": {{"nu"}}, "python": {{"python3"}, {"python"}},
}

// windowsInterpreters replace interpreters on Windows, where the py launcher selects Python 3, and
// python3 is often missing.
var windowsInterpreters = map[string][][]string{"python": {{"py", "-3"}, {"python3"}, {"python"}}}

// checkDate returns the date that run-checks writes, in the local time zone. Tests replace it.
var checkDate = func() string {
	return time.Now().Format(time.DateOnly)
}

// checkResult is the result of one check. Number is the position of its criterion in the Acceptance
// criteria, from 1, or 0 for a script that --check runs and no criterion names. A check runs Command,
// or the script Script, in Language, with Lines lines (Code holds them with --list --verbose).
// Status is pass, fail, timeout, or not-run (with --list). Done is the checkbox before the run.
type checkResult struct {
	Number     int    `json:"number"`
	Criterion  string `json:"criterion"`
	Command    string `json:"command,omitempty"`
	Script     string `json:"script,omitempty"`
	Language   string `json:"language,omitempty"`
	Lines      int    `json:"lines,omitempty"`
	Code       string `json:"code,omitempty"`
	Line       int    `json:"line"`
	Done       bool   `json:"done"`
	InProgress bool   `json:"in-progress,omitempty"`
	// PassingSince, FailingSince, and LastRun are the result fields of the criterion before the run.
	PassingSince string `json:"passing-since,omitempty"`
	FailingSince string `json:"failing-since,omitempty"`
	LastRun      string `json:"last-run,omitempty"`
	Status       string `json:"status"`
	ExitCode     int    `json:"exit-code,omitempty"`
	DurationMS   int64  `json:"duration-ms,omitempty"`
	Output       string `json:"output,omitempty"`
}

// key identifies the check of a result, as criterion.key does.
func (r checkResult) key() string {
	if r.Script != "" {
		return "#" + r.Script
	}
	return r.Command
}

// history is the result fields of the criterion before the run, as the text output shows them.
func (r checkResult) history() string {
	var parts []string
	if r.PassingSince != "" {
		parts = append(parts, "passing since "+r.PassingSince)
	}
	if r.FailingSince != "" {
		parts = append(parts, "failing since "+r.FailingSince)
	}
	if r.LastRun != "" {
		parts = append(parts, "last run "+r.LastRun)
	}
	return strings.Join(parts, ", ")
}

// label is the check as the text output shows it: the command, or the script with its language and
// size.
func (r checkResult) label() string {
	if r.Script == "" {
		return r.Command
	}
	return fmt.Sprintf("[[#%s]] (%s, %d %s)", r.Script, r.Language, r.Lines, plural(r.Lines, "line", "lines"))
}

// manualCriterion is a criterion without a check, which a human or an agent ticks by hand. Number
// is its position in the Acceptance criteria, from 1, and Line its line in the file.
type manualCriterion struct {
	Number     int    `json:"number"`
	Criterion  string `json:"criterion"`
	Line       int    `json:"line"`
	Done       bool   `json:"done"`
	InProgress bool   `json:"in-progress,omitempty"`
}

// checksReport is the result of run-checks. Manual is the number of criteria without a check, and
// Cancelled the number of cancelled criteria ("[-]"), which run-checks skips. ManualCriteria lists
// the criteria without a check. Changed is the number of criterion lines that run-checks changed,
// or would change with --dry-run.
type checksReport struct {
	Name      string        `json:"name"`
	Path      string        `json:"path"`
	Dir       string        `json:"dir"`
	Passed    int           `json:"passed"`
	Failed    int           `json:"failed"`
	Manual    int           `json:"manual"`
	Cancelled int           `json:"cancelled"`
	Changed   int           `json:"changed"`
	Written   bool          `json:"written"`
	Checks    []checkResult `json:"checks"`

	ManualCriteria []manualCriterion `json:"manual-criteria"`
}

// runChecksOptions are the flags of run-checks. criteria and checks select the checks to run: the
// numbers of criteria and the names of scripts. Without either, every check runs.
type runChecksOptions struct {
	dir      string
	timeout  time.Duration
	list     bool
	verbose  bool
	dryRun   bool
	criteria []int
	checks   []string
}

// runChecks runs the selected checks of the issue reference in order, and sets the checkbox of each
// to its result. It holds the lock of the repo only to write, because a check can run for minutes.
func runChecks(ctx context.Context, root, reference string, o runChecksOptions, progress io.Writer) (checksReport, error) {
	x := newIndex(root)
	name, issue, doc, err := loadIssue(x, reference)
	if err != nil {
		return checksReport{}, err
	}
	criteria, scripts, problems := checks.Parse(doc.Body)
	if len(problems) > 0 {
		p := problems[0]
		return checksReport{}, fmt.Errorf("%s:%d: %s. Fix the line, then run the checks again.", relative(root, issue.Path), fileLine(doc, p.Line), p.Message)
	}
	selected, err := selectChecks(criteria, scripts, o)
	if err != nil {
		return checksReport{}, err
	}
	report := checksReport{Name: name, Path: relative(root, issue.Path), Checks: []checkResult{}, ManualCriteria: []manualCriterion{}}
	report.Dir, err = checkDir(root, o.dir, issuefile.ParseMetadata(doc.Get("metadata")))
	if err != nil {
		return checksReport{}, err
	}
	for i, c := range criteria {
		switch {
		case c.Cancelled():
			report.Cancelled++
		case c.Key() == "":
			report.Manual++
			report.ManualCriteria = append(report.ManualCriteria, manualCriterion{Number: i + 1, Criterion: c.Text, Line: fileLine(doc, c.Line), Done: c.Done, InProgress: c.Status == '/'})
		}
	}
	date := checkDate()
	for _, result := range selected {
		if result.Number > 0 {
			result.Line = fileLine(doc, criteria[result.Number-1].Line)
		} else {
			result.Line = fileLine(doc, scripts[result.Script].Line)
		}
		if result.Script != "" {
			s := scripts[result.Script]
			result.Language, result.Lines = s.Language, len(s.Code)
			if o.list && o.verbose {
				result.Code = strings.Join(s.Code, "\n")
			}
		}
		if !o.list {
			fmt.Fprintf(progress, "$ %s\n", result.label())
			if result.Script != "" {
				runScript(ctx, report.Dir, o.timeout, scripts[result.Script], &result)
			} else if shell, err := findInterpreter("sh", runtime.GOOS, exec.LookPath); err != nil {
				result.Status, result.ExitCode, result.Output = "fail", -1, err.Error()
			} else {
				runCheck(ctx, report.Dir, o.timeout, append(shell, "-c", result.Command), &result)
			}
			if ctx.Err() != nil {
				return checksReport{}, errors.New("The checks were interrupted. No criterion changed.")
			}
			if result.Status == "pass" {
				report.Passed++
			} else {
				report.Failed++
			}
			if line := doc.Body[criteria[max(result.Number-1, 0)].Line]; result.Number > 0 && checks.CheckedLine(line, result.Status == "pass", date) != line {
				report.Changed++
			}
		}
		report.Checks = append(report.Checks, result)
	}
	if o.list || o.dryRun || report.Changed == 0 {
		return report, nil
	}
	report.Path, err = writeCheckResults(root, name, report.Checks, date)
	report.Written = err == nil
	return report, err
}

// selectChecks returns a result to fill for each check that o selects, in the order of the file:
// every criterion with a check, or the criteria with the numbers of --criterion and the criteria
// whose check is a script of --check. A script of --check that no criterion names runs alone.
func selectChecks(criteria []checks.Criterion, scripts map[string]checks.Script, o runChecksOptions) ([]checkResult, error) {
	all := len(o.criteria) == 0 && len(o.checks) == 0
	chosen := map[int]bool{}
	for _, n := range o.criteria {
		if n < 1 || n > len(criteria) {
			return nil, fmt.Errorf("--criterion %d does not exist: the issue has %d %s.", n, len(criteria), plural(len(criteria), "criterion", "criteria"))
		}
		if criteria[n-1].Cancelled() {
			return nil, fmt.Errorf("--criterion %d is cancelled ([-]), and run-checks skips it: %q.", n, criteria[n-1].Text)
		}
		if criteria[n-1].Key() == "" {
			return nil, fmt.Errorf("--criterion %d has no check: %q.", n, criteria[n-1].Text)
		}
		chosen[n] = true
	}
	var alone []string
	for _, name := range o.checks {
		name = strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(name, "[[#"), "]]"), "#")
		if _, ok := scripts[name]; !ok {
			return nil, fmt.Errorf("--check %s: the %s section has no script %q. Its scripts are: %s.", name, checks.ScriptsSection, name, scriptNames(scripts))
		}
		named := false
		for i, c := range criteria {
			if c.Script == name && !c.Cancelled() {
				chosen[i+1], named = true, true
			}
		}
		if !named && !slices.Contains(alone, name) {
			alone = append(alone, name)
		}
	}
	var results []checkResult
	for i, c := range criteria {
		if c.Key() == "" || c.Cancelled() || !all && !chosen[i+1] {
			continue
		}
		results = append(results, checkResult{
			Number: i + 1, Criterion: c.Text, Command: c.Command, Script: c.Script, Done: c.Done, InProgress: c.Status == '/',
			PassingSince: c.Results.PassingSince, FailingSince: c.Results.FailingSince, LastRun: c.Results.LastRun, Status: "not-run",
		})
	}
	for _, name := range alone {
		results = append(results, checkResult{Script: name, Status: "not-run"})
	}
	return results, nil
}

// scriptNames returns the sorted names of scripts, for a message.
func scriptNames(scripts map[string]checks.Script) string {
	if len(scripts) == 0 {
		return "none"
	}
	names := slices.Sorted(maps.Keys(scripts))
	return strings.Join(names, ", ")
}

// writeCheckResults sets the checkboxes of the issue to the results, under the lock of the repo. The
// issue is read again, because another command can change it while the checks run. A result goes to
// the criterion with its number when that criterion still has the same check, else to the first
// other criterion with the same check.
func writeCheckResults(root, name string, results []checkResult, date string) (string, error) {
	unlock, err := lockIssues(root)
	if err != nil {
		return "", err
	}
	defer unlock()
	_, issue, doc, err := loadIssue(newIndex(root), name)
	if err != nil {
		return "", err
	}
	criteria, _ := checks.ParseCriteria(doc.Body)
	used := map[int]bool{}
	for _, result := range results {
		if result.Number == 0 {
			continue
		}
		target := -1
		if n := result.Number - 1; n < len(criteria) && criteria[n].Key() == result.key() && !used[n] && !criteria[n].Cancelled() {
			target = n
		} else {
			for i, c := range criteria {
				if !used[i] && c.Key() == result.key() && !c.Cancelled() {
					target = i
					break
				}
			}
		}
		if target >= 0 {
			used[target] = true
			line := criteria[target].Line
			doc.Body[line] = checks.CheckedLine(doc.Body[line], result.Status == "pass", date)
		}
	}
	if err := doc.Save(issue.Path); err != nil {
		return "", err
	}
	return relative(root, issue.Path), nil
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

// runScript writes the code of s to a temporary file, and runs the file with the interpreter of its
// language, as runCheck does.
func runScript(ctx context.Context, dir string, timeout time.Duration, s checks.Script, result *checkResult) {
	interpreter, err := findInterpreter(s.Language, runtime.GOOS, exec.LookPath)
	if err != nil {
		result.Status, result.ExitCode, result.Output = "fail", -1, err.Error()
		return
	}
	temp, err := os.MkdirTemp("", "sisyphus-check-")
	if err != nil {
		result.Status, result.ExitCode, result.Output = "fail", -1, err.Error()
		return
	}
	defer os.RemoveAll(temp)
	file := filepath.Join(temp, s.Name)
	if err := os.WriteFile(file, []byte(strings.Join(s.Code, "\n")+"\n"), 0o600); err != nil {
		result.Status, result.ExitCode, result.Output = "fail", -1, err.Error()
		return
	}
	runCheck(ctx, dir, timeout, append(interpreter, file), result)
}

// findInterpreter returns the command that runs a check in language on goos: the program, then its
// first arguments. On Windows, sh and bash also come from Git for Windows, which does not put them
// on PATH.
func findInterpreter(language, goos string, lookPath func(string) (string, error)) ([]string, error) {
	candidates := interpreters[language]
	if goos == "windows" && windowsInterpreters[language] != nil {
		candidates = windowsInterpreters[language]
	}
	for _, candidate := range candidates {
		if path, err := lookPath(candidate[0]); err == nil && (goos != "windows" || !windowsStub(path)) {
			return append([]string{path}, candidate[1:]...), nil
		}
	}
	if goos == "windows" && (language == "sh" || language == "bash") {
		if git, err := lookPath("git"); err == nil {
			// git.exe is in <Git>\cmd, <Git>\bin, or <Git>\mingw64\bin.
			for i, dir := 0, filepath.Dir(git); i < 3; i, dir = i+1, filepath.Dir(dir) {
				for _, bin := range []string{"bin", filepath.Join("usr", "bin")} {
					if path, err := lookPath(filepath.Join(dir, bin, language+".exe")); err == nil {
						return []string{path}, nil
					}
				}
			}
		}
		return nil, fmt.Errorf("The interpreter %s of the language %s is not installed. Install Git for Windows, which has it.", language, language)
	}
	return nil, fmt.Errorf("The interpreter %s of the language %s is not installed.", candidates[0][0], language)
}

// windowsStub reports whether path is a program that only looks like an interpreter: the Microsoft
// Store alias of python, which opens the Store, or the bash of WSL, which runs in another file system.
func windowsStub(path string) bool {
	p := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	return strings.Contains(p, "/microsoft/windowsapps/") || strings.HasSuffix(p, "/windows/system32/bash.exe")
}

// runCheck runs argv in dir, and records its status, exit code, duration, and, when it fails, the
// end of its output.
func runCheck(ctx context.Context, dir string, timeout time.Duration, argv []string, result *checkResult) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	cmd.WaitDelay = time.Second
	started := time.Now()
	release, err := startProcessTree(cmd)
	if err == nil {
		err = cmd.Wait()
		release()
	}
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
	lines := markdown.SplitLines(strings.TrimRight(text, "\n"))
	if len(lines) > n {
		lines = append([]string{fmt.Sprintf("… %d lines left out", len(lines)-n)}, lines[len(lines)-n:]...)
	}
	return strings.Join(lines, "\n")
}

// fileLine returns the line number in the file of the body line at index.
func fileLine(doc *issuefile.Document, index int) int {
	return len(doc.Front) + 2 + index + 1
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
			"each checkbox to the result: [x] for a pass, [ ] for a failure. A check is a line indented below " +
			"its item: \"check: `<command>`\", which sisyphus runs with sh -c, or \"check: [[#<script-name>]]\", " +
			"which runs the script below the heading \"### <script-name>\" of the " + checks.ScriptsSection + " section " +
			"with the interpreter of its fence language: " + checks.LanguageList + ". Exit code 0 is a pass. A " +
			"criterion without a check does not change.\n\n" +
			"--criterion and --check run only some checks, and change only their checkboxes. --list shows " +
			"the number of each criterion.\n\n" +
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
			if o.verbose && !o.list {
				return errors.New("--verbose prints the code of the scripts, and needs --list.")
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
	flags.BoolVar(&o.verbose, "verbose", false, "With --list, also print the code of each script.")
	flags.IntSliceVar(&o.criteria, "criterion", nil, "Run only the check of the criterion with this number, from 1, as --list shows it. Repeatable, or comma-separated.")
	flags.StringSliceVar(&o.checks, "check", nil, "Run only the script with this name, and set the checkbox of each criterion that names it. Repeatable, or comma-separated.")
	flags.BoolVar(&o.dryRun, "dry-run", false, "Run the checks, and change no checkbox.")
	flags.BoolVar(&asJSON, "json", false, "Print the result as JSON.")
	cmd.MarkFlagsMutuallyExclusive("list", "dry-run")
	return cmd
}

// checkboxMark is the character in the box of a criterion: x when done, / when in progress.
func checkboxMark(done, inProgress bool) string {
	switch {
	case done:
		return "x"
	case inProgress:
		return "/"
	}
	return " "
}

// writeChecksText prints one line for each check, the end of the output of each failed check, and a
// summary. After a run of every check, it lists the criteria without a check, which a human or an
// agent must evaluate.
func writeChecksText(out io.Writer, report checksReport, o runChecksOptions) {
	for _, c := range report.Checks {
		number := " -"
		if c.Number > 0 {
			number = fmt.Sprintf("%2d", c.Number)
		}
		if o.list {
			mark, text := checkboxMark(c.Done, c.InProgress), c.Criterion
			if c.Number == 0 {
				mark, text = "-", "(no criterion names this script)"
			}
			fmt.Fprintf(out, "%s. [%s] %s\n      check: %s\n", number, mark, text, c.label())
			if history := c.history(); history != "" {
				fmt.Fprintf(out, "      %s\n", history)
			}
			for _, line := range markdown.SplitLines(c.Code) {
				fmt.Fprintf(out, "        %s\n", line)
			}
			continue
		}
		fmt.Fprintf(out, "%s. %-7s %6s  %s\n", number, c.Status, (time.Duration(c.DurationMS) * time.Millisecond).Round(100*time.Millisecond), c.label())
		if c.Status == "fail" {
			fmt.Fprintf(out, "            exit code %d\n", c.ExitCode)
		}
		for _, line := range markdown.SplitLines(c.Output) {
			fmt.Fprintf(out, "            %s\n", line)
		}
	}
	n := len(report.Checks)
	manual := ""
	if report.Manual > 0 {
		manual = fmt.Sprintf(" %d %s no check.", report.Manual, plural(report.Manual, "criterion has", "criteria have"))
	}
	if report.Cancelled > 0 {
		manual += fmt.Sprintf(" %d cancelled %s skipped.", report.Cancelled, plural(report.Cancelled, "criterion is", "criteria are"))
	}
	switch {
	case n == 0:
		fmt.Fprintf(out, "%s has no checks.%s\n", report.Name, manual)
	case o.list:
		fmt.Fprintf(out, "%d %s in %s.%s\n", n, plural(n, "check", "checks"), report.Path, manual)
	default:
		changes := "No criterion changed."
		switch {
		case o.dryRun && report.Changed > 0:
			changes = fmt.Sprintf("%d %s would change, but --dry-run changed nothing.", report.Changed, plural(report.Changed, "criterion", "criteria"))
		case report.Written:
			changes = fmt.Sprintf("%d %s changed in %s.", report.Changed, plural(report.Changed, "criterion", "criteria"), report.Path)
		}
		fmt.Fprintf(out, "%d %s: %d passed, %d failed.%s %s\n", n, plural(n, "check", "checks"), report.Passed, report.Failed, manual, changes)
	}
	if o.list || len(o.criteria) > 0 || len(o.checks) > 0 || len(report.ManualCriteria) == 0 {
		return
	}
	fmt.Fprintln(out, "\nManual Checks Required:")
	for _, c := range report.ManualCriteria {
		fmt.Fprintf(out, "%2d. [%s] %s\n", c.Number, checkboxMark(c.Done, c.InProgress), c.Criterion)
	}
}
