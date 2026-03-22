//go:build !linux

package pdfutil

import "os/exec"

// SetProcessLimits is a no-op on non-Linux platforms.
// Pdeathsig is Linux-specific.
func SetProcessLimits(cmd *exec.Cmd, cfg LimitConfig) {
	// No platform-specific limits available
}
