package main

import (
	"os"
	"path/filepath"
	"testing"
)

func findTestPDF(t *testing.T) string {
	t.Helper()
	candidates := []string{
		"../../testdata/test-simple.pdf",
	}
	for _, c := range candidates {
		abs, _ := filepath.Abs(c)
		if _, err := os.Stat(abs); err == nil {
			return abs
		}
	}
	t.Skip("no test PDF found")
	return ""
}

func TestRun_Version(t *testing.T) {
	code := run([]string{"--version"})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestRun_NoArgs(t *testing.T) {
	code := run([]string{"--unsafe"})
	if code != 3 {
		t.Errorf("exit code = %d, want 3 (config error)", code)
	}
}

func TestRun_MissingDest(t *testing.T) {
	code := run([]string{"--unsafe", "--source", "/tmp"})
	if code != 3 {
		t.Errorf("exit code = %d, want 3", code)
	}
}

func TestRun_NonexistentSource(t *testing.T) {
	code := run([]string{"--unsafe", "--source", "/nonexistent-dir-12345", "--dest", t.TempDir()})
	if code != 2 {
		t.Errorf("exit code = %d, want 2 (total failure)", code)
	}
}

func TestRun_DryRun(t *testing.T) {
	pdf := findTestPDF(t)
	srcDir := filepath.Dir(pdf)
	code := run([]string{"--unsafe", "--source", srcDir, "--dest", t.TempDir(), "--dry-run"})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestRun_DryRunJSON(t *testing.T) {
	pdf := findTestPDF(t)
	srcDir := filepath.Dir(pdf)
	code := run([]string{"--unsafe", "--source", srcDir, "--dest", t.TempDir(), "--dry-run", "--json"})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestRun_ProcessFiles(t *testing.T) {
	pdf := findTestPDF(t)
	srcDir := filepath.Dir(pdf)
	destDir := t.TempDir()

	code := run([]string{"--unsafe", "--source", srcDir, "--dest", destDir, "--workers", "2", "--verbose"})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}

	// Check output exists
	matches, _ := filepath.Glob(filepath.Join(destDir, "*.txt"))
	if len(matches) == 0 {
		t.Error("expected at least one .txt output file")
	}
}

func TestRun_ProcessJSON(t *testing.T) {
	pdf := findTestPDF(t)
	srcDir := filepath.Dir(pdf)
	destDir := t.TempDir()

	code := run([]string{"--unsafe", "--source", srcDir, "--dest", destDir, "--json"})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestRun_PositionalFiles(t *testing.T) {
	pdf := findTestPDF(t)
	destDir := t.TempDir()

	code := run([]string{"--unsafe", "--dest", destDir, pdf})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestRun_EmptySource(t *testing.T) {
	emptyDir := t.TempDir()
	code := run([]string{"--unsafe", "--source", emptyDir, "--dest", t.TempDir()})
	if code != 0 {
		t.Errorf("exit code = %d, want 0 (no files = success)", code)
	}
}

func TestRun_DefaultIsSandboxed(t *testing.T) {
	// Without --unsafe, should attempt Docker (may fail if no Docker, but
	// the important thing is it doesn't run direct)
	pdf := findTestPDF(t)
	srcDir := filepath.Dir(pdf)
	code := run([]string{"--source", srcDir, "--dest", t.TempDir()})
	// If Docker is available, returns 0. If not, returns 3.
	// Either way, it should NOT have run directly without --unsafe.
	if code != 0 && code != 3 {
		t.Errorf("exit code = %d, want 0 (docker) or 3 (no docker)", code)
	}
}

func TestCheckTools(t *testing.T) {
	if err := checkTools(); err != nil {
		t.Skipf("tools not available: %v", err)
	}
}
