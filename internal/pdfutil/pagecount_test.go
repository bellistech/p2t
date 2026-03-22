package pdfutil

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGetPageCount_ValidPDF(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	count, err := GetPageCount(ctx, pdf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count < 1 {
		t.Errorf("expected >= 1 page, got %d", count)
	}
}

func TestGetPageCount_NilContext(t *testing.T) {
	_, err := GetPageCount(nil, "test.pdf")
	if err == nil {
		t.Fatal("expected error for nil context")
	}
}

func TestGetPageCount_EmptyPath(t *testing.T) {
	ctx := context.Background()
	_, err := GetPageCount(ctx, "")
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestGetPageCount_NonexistentFile(t *testing.T) {
	ctx := context.Background()
	_, err := GetPageCount(ctx, "/nonexistent/file.pdf")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestGetPageCount_ContextCancellation(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately
	_, err := GetPageCount(ctx, pdf)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func findTestPDF(t *testing.T) string {
	t.Helper()
	candidates := []string{
		"../../testdata/test-simple.pdf",
		"../testdata/test-simple.pdf",
		"testdata/test-simple.pdf",
	}
	for _, c := range candidates {
		abs, _ := filepath.Abs(c)
		if _, err := os.Stat(abs); err == nil {
			return abs
		}
	}
	t.Skip("no test PDF found — create testdata/test-simple.pdf")
	return ""
}
