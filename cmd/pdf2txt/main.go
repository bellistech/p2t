package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/unheaded/pdf2txt/internal/config"
	"github.com/unheaded/pdf2txt/internal/queue"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cfg, err := config.ParseArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 3
	}

	if cfg.Version {
		fmt.Printf("pdf2txt %s\n", version)
		return 0
	}

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 3
	}

	// Default mode: run inside Docker sandbox
	// --unsafe bypasses the sandbox and runs directly on the host
	if !cfg.Unsafe {
		return runSandboxed(cfg)
	}

	return runDirect(cfg)
}

// runSandboxed launches the conversion inside a hardened Docker container.
// No network, read-only fs, dropped caps, resource limits, non-root user.
func runSandboxed(cfg *config.Config) int {
	// Verify Docker is available
	if _, err := exec.LookPath("docker"); err != nil {
		fmt.Fprintln(os.Stderr, "Error: Docker is required for safe mode (default).")
		fmt.Fprintln(os.Stderr, "       Install Docker, or use --unsafe to run directly on the host.")
		fmt.Fprintln(os.Stderr, "       WARNING: --unsafe processes untrusted PDFs without isolation.")
		return 3
	}

	// Resolve source and dest to absolute paths for bind mounts
	var srcAbs, dstAbs string
	var err error

	if cfg.SourceDir != "" {
		srcAbs, err = filepath.Abs(cfg.SourceDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving source path: %v\n", err)
			return 3
		}
	} else if len(cfg.Files) > 0 {
		// For positional files, use the directory of the first file as source
		srcAbs, err = filepath.Abs(filepath.Dir(cfg.Files[0]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving file path: %v\n", err)
			return 3
		}
	} else {
		fmt.Fprintln(os.Stderr, "Error: --source or file arguments required for sandbox mode.")
		fmt.Fprintln(os.Stderr, "       Stdin pipe is only supported with --unsafe.")
		return 3
	}

	dstAbs, err = filepath.Abs(cfg.DestDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving dest path: %v\n", err)
		return 3
	}

	// Ensure dest directory exists on host
	if err := os.MkdirAll(dstAbs, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating dest directory: %v\n", err)
		return 3
	}

	// Build docker run command
	dockerArgs := []string{
		"run", "--rm",
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--memory=2g",
		"--memory-swap=2g",
		"--cpus=4",
		"--pids-limit=100",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=512m",
		"-v", srcAbs + ":/input:ro",
		"-v", dstAbs + ":/output:rw",
		"pdf2txt:latest",
		"--source", "/input",
		"--dest", "/output",
		"--unsafe", // inside container, run direct (no nested Docker)
	}

	// Forward relevant flags to the container
	if cfg.Workers > 0 {
		dockerArgs = append(dockerArgs, "--workers", fmt.Sprintf("%d", cfg.Workers))
	}
	if cfg.PageWorkers > 0 {
		dockerArgs = append(dockerArgs, "--page-workers", fmt.Sprintf("%d", cfg.PageWorkers))
	}
	if cfg.Verbose {
		dockerArgs = append(dockerArgs, "--verbose")
	}
	if cfg.JSONOutput {
		dockerArgs = append(dockerArgs, "--json")
	}
	if cfg.DryRun {
		dockerArgs = append(dockerArgs, "--dry-run")
	}
	if !cfg.OCREnabled {
		dockerArgs = append(dockerArgs, "--ocr=false")
	}
	if cfg.OCRLanguage != "eng" {
		dockerArgs = append(dockerArgs, "--ocr-lang", cfg.OCRLanguage)
	}
	if cfg.OCRDpi != 300 {
		dockerArgs = append(dockerArgs, "--ocr-dpi", fmt.Sprintf("%d", cfg.OCRDpi))
	}
	if cfg.Overwrite {
		dockerArgs = append(dockerArgs, "--overwrite")
	}
	if cfg.PreserveNames {
		dockerArgs = append(dockerArgs, "--preserve-names")
	}

	if cfg.Verbose && !cfg.JSONOutput {
		fmt.Fprintf(os.Stderr, "Running in Docker sandbox (use --unsafe to bypass)\n")
	}

	cmd := exec.Command("docker", dockerArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "Error running Docker: %v\n", err)
		return 2
	}

	return 0
}

// runDirect runs the conversion directly on the host without Docker isolation.
// This is the --unsafe path.
func runDirect(cfg *config.Config) int {
	// Check tool availability
	if err := checkTools(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 3
	}

	// Setup context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		if cfg.Verbose {
			fmt.Fprintf(os.Stderr, "\nReceived %s, shutting down gracefully...\n", sig)
		}
		cancel()
		// Second signal = force exit
		<-sigCh
		os.Exit(1)
	}()

	// Scan for PDFs — multiple input modes
	cleanNames := !cfg.PreserveNames
	var jobs []queue.Job
	var err error
	if cfg.SourceDir != "" {
		jobs, err = queue.ScanDirectory(cfg.SourceDir, cfg.DestDir, cfg.MaxFileSize, cleanNames)
	} else if len(cfg.Files) > 0 {
		jobs, err = scanFiles(cfg.Files, cfg.DestDir, cfg.MaxFileSize, cleanNames)
	} else {
		// Try stdin pipe
		jobs, err = scanStdin(cfg.DestDir, cfg.MaxFileSize, cleanNames)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning: %v\n", err)
		return 2
	}

	if len(jobs) == 0 {
		fmt.Fprintln(os.Stderr, "No PDF files found to process.")
		return 0
	}

	// Dry run mode
	if cfg.DryRun {
		return dryRun(jobs, cfg)
	}

	// Process
	start := time.Now()

	pool, err := queue.NewWorkerPool(cfg.Workers, cfg.PageWorkers)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating pool: %v\n", err)
		return 3
	}

	if cfg.Verbose && !cfg.JSONOutput {
		pool.SetProgressFunc(func(completed, total int, current string) {
			fmt.Fprintf(os.Stderr, "[%d/%d] %s\n", completed, total, filepath.Base(current))
		})
	}

	for _, j := range jobs {
		pool.Submit(j)
	}

	pool.Start(ctx)

	var results []queue.Result
	for r := range pool.Results() {
		results = append(results, r)

		// Log per-file errors to stderr
		if r.Error != nil && !cfg.JSONOutput {
			fmt.Fprintf(os.Stderr, "FAIL: %s: %v\n", r.Job.InputPath, r.Error)
		}
	}

	duration := time.Since(start)
	report := queue.GenerateReport(results, duration)

	// Output report
	if cfg.JSONOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(report)
	} else if cfg.Verbose {
		fmt.Fprintf(os.Stderr, "\n--- Summary ---\n")
		fmt.Fprintf(os.Stderr, "Files: %d total, %d succeeded, %d failed, %d skipped\n",
			report.TotalFiles, report.Succeeded, report.Failed, report.Skipped)
		fmt.Fprintf(os.Stderr, "Pages: %d total (%d OCR)\n", report.TotalPages, report.OCRPages)
		fmt.Fprintf(os.Stderr, "Bytes: %d extracted\n", report.TotalBytes)
		fmt.Fprintf(os.Stderr, "Time: %v\n", report.Duration.Round(time.Millisecond))
	}

	// Exit code
	switch {
	case report.Failed == 0:
		return 0
	case report.Succeeded > 0:
		return 1 // partial failure
	default:
		return 2 // total failure
	}
}

func dryRun(jobs []queue.Job, cfg *config.Config) int {
	if cfg.JSONOutput {
		type dryRunEntry struct {
			Input  string `json:"input"`
			Output string `json:"output"`
		}
		var entries []dryRunEntry
		for _, j := range jobs {
			entries = append(entries, dryRunEntry{Input: j.InputPath, Output: j.OutputPath})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(entries)
	} else {
		fmt.Printf("Dry run: %d files would be processed\n\n", len(jobs))
		for _, j := range jobs {
			fmt.Printf("  %s → %s\n", j.InputPath, j.OutputPath)
		}
	}
	return 0
}

func scanFiles(files []string, dstDir string, maxSize int64, cleanNames bool) ([]queue.Job, error) {
	var jobs []queue.Job
	for _, f := range files {
		absPath, err := filepath.Abs(f)
		if err != nil {
			continue
		}
		fileJobs, err := queue.ScanDirectory(absPath, dstDir, maxSize, cleanNames)
		if err != nil {
			continue
		}
		jobs = append(jobs, fileJobs...)
	}
	return jobs, nil
}

func scanStdin(dstDir string, maxSize int64, cleanNames bool) ([]queue.Job, error) {
	var jobs []queue.Job
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		absPath, err := filepath.Abs(line)
		if err != nil {
			continue
		}
		fileJobs, err := queue.ScanDirectory(absPath, dstDir, maxSize, cleanNames)
		if err != nil {
			continue
		}
		jobs = append(jobs, fileJobs...)
	}
	return jobs, scanner.Err()
}

func checkTools() error {
	tools := []string{"pdftotext", "pdfinfo"}
	for _, tool := range tools {
		if _, err := findExecutable(tool); err != nil {
			return fmt.Errorf("required tool %q not found in PATH: %w", tool, err)
		}
	}
	return nil
}

func findExecutable(name string) (string, error) {
	return exec.LookPath(name)
}
