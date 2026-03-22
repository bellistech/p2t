package pdfutil

import (
	"context"
	"testing"
	"time"
)

func TestExtractPDFParallel_SmallPDF(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	result, err := ExtractPDFParallel(ctx, pdf, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Text) == 0 {
		t.Log("WARNING: extracted text is empty (may need OCR)")
	}
	if result.TotalPages < 1 {
		t.Errorf("expected >= 1 total pages, got %d", result.TotalPages)
	}
	t.Logf("Extracted %d bytes from %d pages (%d OCR pages)",
		len(result.Text), result.TotalPages, result.OCRPages)
}

func TestExtractPDFParallel_SingleWorker(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	result, err := ExtractPDFParallel(ctx, pdf, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalPages < 1 {
		t.Errorf("expected >= 1 total pages, got %d", result.TotalPages)
	}
}

func TestExtractPDFParallel_ZeroWorkers(t *testing.T) {
	pdf := findTestPDF(t)
	ctx := context.Background()

	_, err := ExtractPDFParallel(ctx, pdf, 0)
	if err == nil {
		t.Fatal("expected error for 0 workers")
	}
}

func TestExtractPDFParallel_ConcurrentAccess(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() {
			_, err := ExtractPDFParallel(ctx, pdf, 2)
			errs <- err
		}()
	}
	for i := 0; i < 4; i++ {
		if err := <-errs; err != nil {
			t.Errorf("concurrent extraction failed: %v", err)
		}
	}
}
