package pdfutil

import (
	"context"
	"testing"
	"time"
)

func TestExtractPageText_ValidPage(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	text, err := ExtractPageText(ctx, pdf, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(text) == 0 {
		t.Log("WARNING: page 1 returned empty text (may need OCR)")
	}
}

func TestExtractPageText_InvalidPage(t *testing.T) {
	pdf := findTestPDF(t)
	ctx := context.Background()

	_, err := ExtractPageText(ctx, pdf, 0)
	if err == nil {
		t.Fatal("expected error for page 0")
	}

	_, err = ExtractPageText(ctx, pdf, -1)
	if err == nil {
		t.Fatal("expected error for negative page")
	}
}

func TestExtractPageText_PageBeyondCount(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	text, err := ExtractPageText(ctx, pdf, 99999)
	if err == nil && len(text) > 0 {
		t.Error("expected empty text or error for page beyond count")
	}
}

func TestExtractPageText_NilContext(t *testing.T) {
	_, err := ExtractPageText(nil, "test.pdf", 1)
	if err == nil {
		t.Fatal("expected error for nil context")
	}
}

func TestExtractPageText_EmptyPath(t *testing.T) {
	ctx := context.Background()
	_, err := ExtractPageText(ctx, "", 1)
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestExtractPageText_Timeout(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	_, err := ExtractPageText(ctx, pdf, 1)
	if err == nil {
		t.Fatal("expected error for timed-out context")
	}
}
