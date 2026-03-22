package pdfutil

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func FuzzExtractPageText(f *testing.F) {
	f.Add(1)
	f.Add(0)
	f.Add(-1)
	f.Add(99999)
	f.Fuzz(func(t *testing.T, pageNum int) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pdf := findTestPDFForFuzz(t)
		if pdf == "" {
			t.Skip("no test PDF")
		}
		// Must not panic regardless of page number
		_, _ = ExtractPageText(ctx, pdf, pageNum)
	})
}

func FuzzValidatePDF(f *testing.F) {
	f.Add([]byte("%PDF-1.4 fake"))
	f.Add([]byte("not a pdf"))
	f.Add([]byte{})
	f.Add([]byte{0x00, 0x00, 0x00, 0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		tmp := filepath.Join(t.TempDir(), "fuzz.pdf")
		os.WriteFile(tmp, data, 0644)
		// Must not panic
		_ = ValidatePDF(tmp, 1<<30)
	})
}

func findTestPDFForFuzz(t *testing.T) string {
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
	return ""
}
