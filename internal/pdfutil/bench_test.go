package pdfutil

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func BenchmarkExtractPageText(b *testing.B) {
	pdf := findBenchPDF(b)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ExtractPageText(ctx, pdf, 1)
	}
}

func BenchmarkExtractPDFParallel_1Worker(b *testing.B) {
	benchParallel(b, 1)
}

func BenchmarkExtractPDFParallel_4Workers(b *testing.B) {
	benchParallel(b, 4)
}

func BenchmarkExtractPDFParallel_8Workers(b *testing.B) {
	benchParallel(b, 8)
}

func benchParallel(b *testing.B, workers int) {
	pdf := findBenchPDF(b)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ExtractPDFParallel(ctx, pdf, workers)
	}
}

func findBenchPDF(b *testing.B) string {
	b.Helper()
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
	b.Skip("no bench PDF found")
	return ""
}
