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
	var jobs []queue.Job
	if cfg.SourceDir != "" {
		jobs, err = queue.ScanDirectory(cfg.SourceDir, cfg.DestDir, cfg.MaxFileSize)
	} else if len(cfg.Files) > 0 {
		jobs, err = scanFiles(cfg.Files, cfg.DestDir, cfg.MaxFileSize)
	} else {
		// Try stdin pipe
		jobs, err = scanStdin(cfg.DestDir, cfg.MaxFileSize)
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

func scanFiles(files []string, dstDir string, maxSize int64) ([]queue.Job, error) {
	var jobs []queue.Job
	for _, f := range files {
		absPath, err := filepath.Abs(f)
		if err != nil {
			continue
		}
		fileJobs, err := queue.ScanDirectory(absPath, dstDir, maxSize)
		if err != nil {
			continue
		}
		jobs = append(jobs, fileJobs...)
	}
	return jobs, nil
}

func scanStdin(dstDir string, maxSize int64) ([]queue.Job, error) {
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
		fileJobs, err := queue.ScanDirectory(absPath, dstDir, maxSize)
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
