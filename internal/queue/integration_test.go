package queue

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFullPipeline(t *testing.T) {
	pdf := findTestPDF(t)

	// Set up source directory with test PDFs
	srcDir := t.TempDir()
	dstDir := t.TempDir()

	// Copy test PDF to source (simulate multiple files)
	data, err := os.ReadFile(pdf)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		subdir := filepath.Join(srcDir, "sub")
		os.MkdirAll(subdir, 0755)
		dst := filepath.Join(srcDir, fmt.Sprintf("doc-%d.pdf", i))
		if err := os.WriteFile(dst, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// Also one in a subdirectory
	subdir := filepath.Join(srcDir, "nested")
	os.MkdirAll(subdir, 0755)
	os.WriteFile(filepath.Join(subdir, "deep.pdf"), data, 0644)

	// Scan
	jobs, err := ScanDirectory(srcDir, dstDir, 1<<30, false, false)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(jobs) != 4 {
		t.Fatalf("expected 4 jobs, got %d", len(jobs))
	}

	// Process via pool
	pool, err := NewWorkerPool(2, 2)
	if err != nil {
		t.Fatal(err)
	}

	for _, j := range jobs {
		pool.Submit(j)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	pool.Start(ctx)

	var results []Result
	for r := range pool.Results() {
		results = append(results, r)
	}

	if len(results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(results))
	}

	// Verify outputs exist
	for _, r := range results {
		if r.Status != StatusComplete {
			t.Errorf("job %s failed: %v", r.Job.InputPath, r.Error)
			continue
		}
		if _, err := os.Stat(r.Job.OutputPath); err != nil {
			t.Errorf("output file missing: %s", r.Job.OutputPath)
		}
	}

	// Generate report
	report := GenerateReport(results, time.Second)
	if report.Succeeded != 4 {
		t.Errorf("expected 4 succeeded in report, got %d", report.Succeeded)
	}
	if report.Failed != 0 {
		t.Errorf("expected 0 failed, got %d", report.Failed)
	}
}

func TestWorkerPool_StressTest(t *testing.T) {
	pdf := findTestPDF(t)
	outDir := t.TempDir()

	pool, err := NewWorkerPool(8, 2)
	if err != nil {
		t.Fatal(err)
	}

	n := 20
	for i := 0; i < n; i++ {
		pool.Submit(Job{
			InputPath:  pdf,
			OutputPath: filepath.Join(outDir, fmt.Sprintf("stress-%d.txt", i)),
			MaxSize:    1 << 30,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	pool.Start(ctx)

	var results []Result
	for r := range pool.Results() {
		results = append(results, r)
	}

	if len(results) != n {
		t.Fatalf("expected %d results, got %d", n, len(results))
	}

	complete := 0
	for _, r := range results {
		if r.Status == StatusComplete {
			complete++
		}
	}

	if complete != n {
		t.Errorf("expected %d complete, got %d", n, complete)
	}
}
