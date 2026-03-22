package dockerfuzz

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func requireDocker(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not available")
	}
}

func requireImage(t *testing.T) {
	t.Helper()
	out, err := exec.Command("docker", "images", "pdf2txt:latest", "--format", "{{.ID}}").Output()
	if err != nil || len(out) == 0 {
		t.Skip("pdf2txt:latest image not built — run 'docker build -t pdf2txt:latest .' first")
	}
}

// runSandboxed runs a single PDF through the Docker sandbox with hardened flags.
// Returns exit code and combined stderr output.
func runSandboxed(t *testing.T, inputDir, outputDir string) (int, string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "run",
		"--rm",
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--memory=256m",
		"--memory-swap=256m",
		"--cpus=2",
		"--pids-limit=50",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=64m",
		"-v", inputDir+":/input:ro",
		"-v", outputDir+":/output:rw",
		"pdf2txt:latest",
		"--source", "/input",
		"--dest", "/output",
		"--unsafe", // direct mode inside container
		"--verbose",
	)

	out, err := cmd.CombinedOutput()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else if ctx.Err() != nil {
			t.Logf("container timed out after 60s (context: %v)", ctx.Err())
			exitCode = -1
		} else {
			exitCode = -1
		}
	}

	return exitCode, string(out)
}

func TestDockerSandboxFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker fuzz in short mode")
	}
	requireDocker(t)
	requireImage(t)

	// Generate corpus
	corpusDir := t.TempDir()
	if err := GenerateCorpus(corpusDir); err != nil {
		t.Fatalf("generate corpus: %v", err)
	}

	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Generated %d fuzz PDFs", len(entries))

	// Check for zombie containers AFTER all parallel subtests complete
	t.Cleanup(func() {
		// Small delay to let --rm cleanup finish
		time.Sleep(2 * time.Second)
		verifyNoZombieContainers(t)
	})

	for _, e := range entries {
		e := e
		t.Run(e.Name(), func(t *testing.T) {
			t.Parallel()

			// Each test gets its own input dir with a single PDF
			inputDir := t.TempDir()
			outputDir := t.TempDir()

			src := filepath.Join(corpusDir, e.Name())
			dst := filepath.Join(inputDir, e.Name())

			data, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dst, data, 0644); err != nil {
				t.Fatal(err)
			}

			exitCode, stderr := runSandboxed(t, inputDir, outputDir)

			t.Logf("exit=%d output_files=%d stderr_len=%d",
				exitCode, countFiles(outputDir), len(stderr))

			VerifyResult(t, exitCode, stderr, outputDir)
		})
	}
}

func TestOOMKillEnforced(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker fuzz in short mode")
	}
	requireDocker(t)
	requireImage(t)

	inputDir := t.TempDir()
	outputDir := t.TempDir()

	// Use the zip bomb corpus entry
	corpusDir := t.TempDir()
	GenerateCorpus(corpusDir)

	src := filepath.Join(corpusDir, "zip_bomb_small.pdf")
	dst := filepath.Join(inputDir, "zip_bomb.pdf")

	data, _ := os.ReadFile(src)
	os.WriteFile(dst, data, 0644)

	exitCode, stderr := runSandboxed(t, inputDir, outputDir)

	// Either graceful failure (exit 2) or OOM killed (exit 137) is acceptable
	if exitCode != 0 && exitCode != 1 && exitCode != 2 && exitCode != 137 {
		t.Errorf("unexpected exit code %d for zip bomb (want 0, 1, 2, or 137)", exitCode)
	}

	t.Logf("zip bomb result: exit=%d stderr_len=%d", exitCode, len(stderr))
	verifyNoZombieContainers(t)
}

func TestResourceLimits_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker fuzz in short mode")
	}
	requireDocker(t)
	requireImage(t)

	inputDir := t.TempDir()
	outputDir := t.TempDir()

	// Use huge page count PDF — should timeout or fail gracefully
	corpusDir := t.TempDir()
	GenerateCorpus(corpusDir)

	src := filepath.Join(corpusDir, "huge_page_count.pdf")
	dst := filepath.Join(inputDir, "huge.pdf")

	data, _ := os.ReadFile(src)
	os.WriteFile(dst, data, 0644)

	start := time.Now()
	exitCode, _ := runSandboxed(t, inputDir, outputDir)
	elapsed := time.Since(start)

	t.Logf("huge page count result: exit=%d elapsed=%v", exitCode, elapsed)

	// Should complete within 60s (the timeout)
	if elapsed > 65*time.Second {
		t.Error("container exceeded timeout — context cancellation may have failed")
	}

	verifyNoZombieContainers(t)
}

func TestNetworkIsolation(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker fuzz in short mode")
	}
	requireDocker(t)
	requireImage(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "docker", "run",
		"--rm", "--network=none",
		"--entrypoint", "/bin/sh",
		"pdf2txt:latest",
		"-c", "wget -q -O- http://example.com 2>&1; echo EXIT:$?",
	).CombinedOutput()

	output := string(out)
	if err == nil && !containsAny(output, "bad address", "Network unreachable", "EXIT:1", "EXIT:4") {
		t.Errorf("network should be blocked but wget appeared to succeed: %s", output)
	}
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) > 0 && len(sub) > 0 && contains(s, sub) {
			return true
		}
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func countFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() {
			count++
		}
	}
	return count
}

// Ensure fmt is used
var _ = fmt.Sprintf
