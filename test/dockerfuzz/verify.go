package dockerfuzz

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// VerifyResult checks all safety invariants after a sandboxed PDF processing run.
// Note: zombie container check is deliberately excluded here — it must run after
// all parallel tests complete, not per-test (containers with --rm may still be
// cleaning up while other tests check).
func VerifyResult(t *testing.T, exitCode int, stderr string, outputDir string) {
	t.Helper()

	verifyCleanExit(t, exitCode, stderr)
	verifyNoFileEscape(t, outputDir)
	verifyOutputValidity(t, outputDir)
}

// verifyCleanExit checks that the process didn't panic or segfault.
// Acceptable exit codes: 0 (success), 1 (partial), 2 (total failure), 137 (OOM killed).
func verifyCleanExit(t *testing.T, exitCode int, stderr string) {
	t.Helper()

	acceptable := map[int]bool{0: true, 1: true, 2: true, 137: true}
	if !acceptable[exitCode] {
		t.Errorf("unexpected exit code %d (want 0, 1, 2, or 137)", exitCode)
	}

	// Scan for Go panics or runtime errors
	badSignals := []string{"panic:", "runtime error:", "signal: segmentation fault", "SIGSEGV"}
	for _, sig := range badSignals {
		if strings.Contains(stderr, sig) {
			t.Errorf("detected crash indicator in stderr: %q", sig)
		}
	}
}

// verifyNoFileEscape checks that only expected file types appear in the output directory.
func verifyNoFileEscape(t *testing.T, outputDir string) {
	t.Helper()

	err := filepath.WalkDir(outputDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		// Only .txt, .json, and .tmp (mid-write) files are expected
		ext := filepath.Ext(name)
		switch ext {
		case ".txt", ".json":
			// expected
		case ".tmp":
			t.Errorf("orphan .tmp file found (atomic write didn't clean up): %s", name)
		default:
			t.Errorf("unexpected file type in output: %s", name)
		}
		return nil
	})
	if err != nil {
		t.Errorf("walking output dir: %v", err)
	}
}

// verifyOutputValidity checks that any .txt output is valid UTF-8 and non-binary.
func verifyOutputValidity(t *testing.T, outputDir string) {
	t.Helper()

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".txt" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(outputDir, e.Name()))
		if err != nil {
			continue
		}
		if len(data) > 0 && !utf8.Valid(data) {
			t.Errorf("output file %s contains invalid UTF-8", e.Name())
		}
	}
}

// verifyNoZombieContainers checks that no pdf2txt containers are lingering.
func verifyNoZombieContainers(t *testing.T) {
	t.Helper()

	out, err := exec.Command("docker", "ps", "-a",
		"--filter", "ancestor=pdf2txt:latest",
		"--format", "{{.ID}}").Output()
	if err != nil {
		return // docker might not be available, skip check
	}
	if ids := strings.TrimSpace(string(out)); ids != "" {
		t.Errorf("zombie containers detected: %s", ids)
	}
}
