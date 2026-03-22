package queue

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func findTestPDF(t *testing.T) string {
	t.Helper()
	candidates := []string{
		"../../testdata/test-simple.pdf",
		"../testdata/test-simple.pdf",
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

func TestWorkerPool_SingleFile(t *testing.T) {
	pdf := findTestPDF(t)
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, "test.txt")

	pool, err := NewWorkerPool(1, 1)
	if err != nil {
		t.Fatal(err)
	}

	pool.Submit(Job{
		InputPath:  pdf,
		OutputPath: outPath,
		MaxSize:    1 << 30,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool.Start(ctx)

	var results []Result
	for r := range pool.Results() {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != StatusComplete {
		t.Errorf("expected complete, got %s: %v", results[0].Status, results[0].Error)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Errorf("output file not created: %v", err)
	}
}

func TestWorkerPool_MultipleFiles(t *testing.T) {
	pdf := findTestPDF(t)
	outDir := t.TempDir()

	pool, err := NewWorkerPool(4, 2)
	if err != nil {
		t.Fatal(err)
	}

	n := 5
	for i := 0; i < n; i++ {
		pool.Submit(Job{
			InputPath:  pdf,
			OutputPath: filepath.Join(outDir, fmt.Sprintf("out-%d.txt", i)),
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

	for i, r := range results {
		if r.Status != StatusComplete {
			t.Errorf("result %d: expected complete, got %s: %v", i, r.Status, r.Error)
		}
	}
}

func TestWorkerPool_ContextCancellation(t *testing.T) {
	pdf := findTestPDF(t)
	outDir := t.TempDir()

	pool, err := NewWorkerPool(1, 1)
	if err != nil {
		t.Fatal(err)
	}

	// Submit many jobs
	for i := 0; i < 20; i++ {
		pool.Submit(Job{
			InputPath:  pdf,
			OutputPath: filepath.Join(outDir, fmt.Sprintf("out-%d.txt", i)),
			MaxSize:    1 << 30,
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	// Cancel after a short delay
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	pool.Start(ctx)

	var results []Result
	for r := range pool.Results() {
		results = append(results, r)
	}

	if len(results) != 20 {
		t.Fatalf("expected 20 results, got %d", len(results))
	}
}

func TestWorkerPool_InvalidWorkerCount(t *testing.T) {
	_, err := NewWorkerPool(0, 1)
	if err == nil {
		t.Fatal("expected error for 0 workers")
	}
}

func TestWorkerPool_BadFileDontKillPool(t *testing.T) {
	pdf := findTestPDF(t)
	outDir := t.TempDir()

	pool, err := NewWorkerPool(2, 1)
	if err != nil {
		t.Fatal(err)
	}

	// Bad file
	pool.Submit(Job{
		InputPath:  "/nonexistent.pdf",
		OutputPath: filepath.Join(outDir, "bad.txt"),
		MaxSize:    1 << 30,
	})
	// Good file
	pool.Submit(Job{
		InputPath:  pdf,
		OutputPath: filepath.Join(outDir, "good.txt"),
		MaxSize:    1 << 30,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool.Start(ctx)

	var failed, succeeded int
	for r := range pool.Results() {
		if r.Status == StatusComplete {
			succeeded++
		} else {
			failed++
		}
	}

	if succeeded != 1 {
		t.Errorf("expected 1 succeeded, got %d", succeeded)
	}
	if failed != 1 {
		t.Errorf("expected 1 failed, got %d", failed)
	}
}

func TestWorkerPool_Progress(t *testing.T) {
	pdf := findTestPDF(t)
	outDir := t.TempDir()

	pool, err := NewWorkerPool(2, 1)
	if err != nil {
		t.Fatal(err)
	}

	var progressCalls atomic.Int32
	pool.SetProgressFunc(func(completed, total int, current string) {
		progressCalls.Add(1)
	})

	n := 3
	for i := 0; i < n; i++ {
		pool.Submit(Job{
			InputPath:  pdf,
			OutputPath: filepath.Join(outDir, fmt.Sprintf("out-%d.txt", i)),
			MaxSize:    1 << 30,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool.Start(ctx)

	for range pool.Results() {
	}

	if got := int(progressCalls.Load()); got != n {
		t.Errorf("expected %d progress calls, got %d", n, got)
	}
}

