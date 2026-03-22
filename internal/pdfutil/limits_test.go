package pdfutil

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestSetProcessLimits(t *testing.T) {
	cmd := exec.Command("echo", "test")
	SetProcessLimits(cmd, DefaultLimits())

	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr should be set")
	}
	if cmd.SysProcAttr.Pdeathsig != syscall.SIGKILL {
		t.Error("Pdeathsig should be SIGKILL")
	}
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

func TestSetProcessLimits_NilSysProcAttr(t *testing.T) {
	cmd := exec.Command("echo", "test")
	cmd.SysProcAttr = nil
	SetProcessLimits(cmd, DefaultLimits())
	if cmd.SysProcAttr == nil {
		t.Fatal("should create SysProcAttr when nil")
	}
}
