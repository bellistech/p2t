package pdfutil

import (
	"os/exec"
	"syscall"
)

// SetProcessLimits applies resource limits to a child process command.
// On Linux, sets Pdeathsig so child dies when parent dies.
func SetProcessLimits(cmd *exec.Cmd, cfg LimitConfig) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
}
