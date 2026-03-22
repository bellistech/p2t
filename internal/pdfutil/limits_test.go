package pdfutil

import (
	"os/exec"
	"testing"
)

func TestSetProcessLimits(t *testing.T) {
	cmd := exec.Command("echo", "test")
	SetProcessLimits(cmd, DefaultLimits())
	// Should not panic
}

func TestDefaultLimits(t *testing.T) {
	limits := DefaultLimits()
	if limits.MaxMemoryBytes == 0 {
		t.Error("MaxMemoryBytes should be > 0")
	}
	if limits.MaxCPUSeconds == 0 {
		t.Error("MaxCPUSeconds should be > 0")
	}
	if limits.MaxFileSizeBytes == 0 {
		t.Error("MaxFileSizeBytes should be > 0")
	}
}

func TestApplyLimitsToExtraction(t *testing.T) {
	cmd := exec.Command("echo", "test")
	ApplyLimitsToExtraction(cmd)
	// Should not panic
}

func TestSetProcessLimits_NilSysProcAttr(t *testing.T) {
	cmd := exec.Command("echo", "test")
	cmd.SysProcAttr = nil
	SetProcessLimits(cmd, DefaultLimits())
	// Should not panic
}
