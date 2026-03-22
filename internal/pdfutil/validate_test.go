package pdfutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidatePDF_ValidFile(t *testing.T) {
	pdf := findTestPDF(t)
	if err := ValidatePDF(pdf, 1<<30); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidatePDF_EmptyPath(t *testing.T) {
	if err := ValidatePDF("", 1<<30); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestValidatePDF_NonexistentFile(t *testing.T) {
	if err := ValidatePDF("/nonexistent.pdf", 1<<30); err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestValidatePDF_NotPDF(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "not-a-pdf.pdf")
	os.WriteFile(tmp, []byte("this is not a pdf"), 0644)

	if err := ValidatePDF(tmp, 1<<30); err == nil {
		t.Fatal("expected error for non-PDF file")
	}
}

func TestValidatePDF_TooLarge(t *testing.T) {
	pdf := findTestPDF(t)
	if err := ValidatePDF(pdf, 1); err == nil {
		t.Fatal("expected error for file exceeding max size")
	}
}

func TestValidatePDF_Symlink(t *testing.T) {
	pdf := findTestPDF(t)
	link := filepath.Join(t.TempDir(), "link.pdf")
	os.Symlink(pdf, link)

	if err := ValidatePDF(link, 1<<30); err == nil {
		t.Fatal("expected error for symlink")
	}
}

func TestValidatePDF_Directory(t *testing.T) {
	if err := ValidatePDF(t.TempDir(), 1<<30); err == nil {
		t.Fatal("expected error for directory")
	}
}
