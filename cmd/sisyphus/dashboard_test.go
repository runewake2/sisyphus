package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeDashboard puts a sisyphus-dash on PATH that prints its arguments, one on each line, and exits.
func fakeDashboard(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake sisyphus-dash is a shell script")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done\n"
	if err := os.WriteFile(filepath.Join(dir, dashboardBinary), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestDashboardServesTheIssuesOfTheRepoOnThePort(t *testing.T) {
	r := newTestRepo(t)
	fakeDashboard(t)

	res := r.mustRun("dashboard", "--port", "8080")

	equal(t, "-issues\n"+filepath.Join(r.root, "issues")+"\n-addr\n127.0.0.1:8080\n-vault\n"+filepath.Base(r.root)+"\n", res.output)
}

func TestDashboardUsesPort8484ByDefault(t *testing.T) {
	r := newTestRepo(t)
	fakeDashboard(t)

	contains(t, r.mustRun("dashboard").output, "127.0.0.1:8484\n")
}

func TestDashboardRefusesAPortOutOfRange(t *testing.T) {
	r := newTestRepo(t)
	fakeDashboard(t)

	res := r.run("dashboard", "--port", "70000")

	equal(t, 1, res.exit)
	contains(t, res.error, "--port 70000 is not a port")
}

func TestDashboardWithoutSisyphusDashTellsHowToInstallIt(t *testing.T) {
	r := newTestRepo(t)
	t.Setenv("PATH", t.TempDir())

	res := r.run("dashboard")

	equal(t, 1, res.exit)
	contains(t, res.error, "make install")
}

func TestDashboardReportsAFailureOfSisyphusDash(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake sisyphus-dash is a shell script")
	}
	r := newTestRepo(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, dashboardBinary), []byte("#!/bin/sh\necho 'address already in use' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	res := r.run("dashboard")

	equal(t, 1, res.exit)
	contains(t, res.error, "address already in use")
	contains(t, res.error, "sisyphus-dash: exit status 1")
}

func TestDashboardNamesTheVaultAfterTheFirstJJWorkspace(t *testing.T) {
	parent := t.TempDir()
	first, second := filepath.Join(parent, "widgets"), filepath.Join(parent, "widgets-fix-login")
	for _, dir := range []string{filepath.Join(first, ".jj", "repo"), filepath.Join(second, ".jj")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(second, ".jj", "repo"), []byte("../../widgets/.jj/repo"), 0o644); err != nil {
		t.Fatal(err)
	}

	equal(t, "widgets", vaultName(second))
	equal(t, "widgets", vaultName(first))
}

func TestDashboardNamesTheVaultAfterTheGitWorktree(t *testing.T) {
	root := filepath.Join(t.TempDir(), "widgets")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	equal(t, "widgets", vaultName(root))
}
