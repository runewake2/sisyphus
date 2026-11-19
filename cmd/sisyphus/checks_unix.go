//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// stopProcessGroup runs cmd in a process group of its own, and makes a cancel kill the whole group,
// so that the children of a check, for example the test binaries of go test, stop too.
func stopProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
