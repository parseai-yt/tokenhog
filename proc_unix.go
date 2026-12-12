//go:build unix

package main

import (
	"os/exec"
	"syscall"
)

// killGroup makes a timeout stop the whole command, pipelines and background
// children included, not only the shell that started them.
func killGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
