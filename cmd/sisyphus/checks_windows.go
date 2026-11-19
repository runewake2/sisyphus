//go:build windows

package main

import "os/exec"

// stopProcessGroup does nothing on Windows: a cancel kills only the shell of the check.
func stopProcessGroup(cmd *exec.Cmd) {}
