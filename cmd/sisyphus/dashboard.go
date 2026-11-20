package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/spf13/cobra"
)

// dashboardBinary is a separate command, so that sisyphus itself has no web server and no front end.
const dashboardBinary = "sisyphus-dash"

var errDashboardNotInstalled = errors.New(dashboardBinary + " is not installed. Install it with `make install` in " +
	"cmd/sisyphus-dash of the sisyphus repo, then put it on PATH or beside the sisyphus binary.")

func dashboardCommand(findRoot func() (string, error)) *cobra.Command {
	var port int
	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Serve a web dashboard of the issues of this repo.",
		Long: "Serve a web dashboard of the issues of this repo on http://127.0.0.1:<port>, until you stop " +
			"it with Ctrl-C. The dashboard is the separate command sisyphus-dash. It reads the issue files and " +
			"never writes them, and it shows each change within a few seconds.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if port < 1 || port > 65535 {
				return fmt.Errorf("--port %d is not a port. Give a number from 1 to 65535.", port)
			}
			root, err := findRoot()
			if err != nil {
				return err
			}
			path, err := findDashboard()
			if err != nil {
				return err
			}
			dash := exec.Command(path,
				"-issues", filepath.Join(root, "issues"),
				"-addr", "127.0.0.1:"+strconv.Itoa(port),
				"-vault", vaultName(root),
			)
			dash.Stdin, dash.Stdout, dash.Stderr = os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr()
			return runForwardingSignals(dash)
		},
	}
	cmd.Flags().IntVar(&port, "port", 8484, "The port on 127.0.0.1 to serve the dashboard on.")
	return cmd
}

// vaultName is the directory name of the first jj workspace or git worktree of the repo, because
// that copy is the one that a user opens in Obsidian.
func vaultName(root string) string {
	shared, workingCopy, ok := findSharedState(root)
	if !ok {
		return filepath.Base(root)
	}
	dir := filepath.Dir(shared) // <first>/.jj/repo or <first>/.git
	if filepath.Base(dir) == "repo" {
		dir = filepath.Dir(dir)
	}
	if name := filepath.Base(dir); name != ".jj" && name != ".git" {
		return filepath.Base(workingCopy)
	}
	return filepath.Base(filepath.Dir(dir))
}

// findDashboard looks on PATH, then beside the sisyphus binary, where go install puts both commands.
func findDashboard() (string, error) {
	if path, err := exec.LookPath(dashboardBinary); err == nil {
		return path, nil
	}
	if exe, err := os.Executable(); err == nil {
		if path, err := exec.LookPath(filepath.Join(filepath.Dir(exe), dashboardBinary)); err == nil {
			return path, nil
		}
	}
	return "", errDashboardNotInstalled
}

// runForwardingSignals passes an interrupt to the child, so that a stop of sisyphus by a signal
// that only it gets, such as a kill, also stops the dashboard.
func runForwardingSignals(child *exec.Cmd) error {
	if err := child.Start(); err != nil {
		return fmt.Errorf("start %s: %w", dashboardBinary, err)
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	for {
		select {
		case sig := <-signals:
			if child.Process.Signal(sig) != nil {
				_ = child.Process.Kill()
			}
		case err := <-done:
			var exit *exec.ExitError
			if errors.As(err, &exit) && !exit.Exited() {
				// The child stopped because of a signal, which is the normal way to stop a server.
				return nil
			}
			if err != nil {
				return fmt.Errorf("%s: %w", dashboardBinary, err)
			}
			return nil
		}
	}
}
