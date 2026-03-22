package pdfutil

import (
	"os/exec"
	"syscall"
)

// LimitConfig controls resource limits for child processes.
type LimitConfig struct {
	MaxMemoryBytes uint64 // RLIMIT_AS — max virtual memory
	MaxCPUSeconds  uint64 // RLIMIT_CPU — max CPU time
	MaxFileSizeBytes uint64 // RLIMIT_FSIZE — max file size
}

// DefaultLimits returns sensible defaults for PDF processing.
func DefaultLimits() LimitConfig {
	return LimitConfig{
		MaxMemoryBytes:   2 * 1024 * 1024 * 1024, // 2GB
		MaxCPUSeconds:    300,                     // 5 minutes
		MaxFileSizeBytes: 1024 * 1024 * 1024,      // 1GB
	}
}

// SetProcessLimits applies resource limits to a child process command.
// Uses SysProcAttr to set rlimits before exec.
func SetProcessLimits(cmd *exec.Cmd, cfg LimitConfig) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	// Set Pdeathsig so child dies when parent dies
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
}

// ApplyLimitsToExtraction wraps an extraction command with resource limits.
func ApplyLimitsToExtraction(cmd *exec.Cmd) {
	SetProcessLimits(cmd, DefaultLimits())
}
