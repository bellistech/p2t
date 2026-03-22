package queue

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/unheaded/pdf2txt/internal/pdfutil"
)

// ProcessFile runs the full extraction pipeline for a single PDF.
// 1. Validate PDF
// 2. Extract text (parallel pages)
// 3. Write output atomically (.tmp → rename)
// 4. Return Result with stats
func ProcessFile(ctx context.Context, job Job, pageWorkers int) Result {
	start := time.Now()

	// Validate
	if err := pdfutil.ValidatePDF(job.InputPath, job.MaxSize); err != nil {
		return Result{
			Job:      job,
			Status:   StatusFailed,
			Duration: time.Since(start),
			Error:    fmt.Errorf("validation: %w", err),
		}
	}

	// Extract
	extraction, err := pdfutil.ExtractPDFParallel(ctx, job.InputPath, pageWorkers)
	if err != nil {
		return Result{
			Job:      job,
			Status:   StatusFailed,
			Duration: time.Since(start),
			Error:    fmt.Errorf("extraction: %w", err),
		}
	}

	// Ensure output directory exists
	outDir := filepath.Dir(job.OutputPath)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return Result{
			Job:      job,
			Status:   StatusFailed,
			Duration: time.Since(start),
			Error:    fmt.Errorf("create output dir: %w", err),
		}
	}

	// Atomic write: write to .tmp, then rename (BlackMage T6)
	tmpPath := job.OutputPath + ".tmp"
	if err := os.WriteFile(tmpPath, extraction.Text, 0644); err != nil {
		os.Remove(tmpPath) // cleanup on error
		return Result{
			Job:      job,
			Status:   StatusFailed,
			Duration: time.Since(start),
			Error:    fmt.Errorf("write temp file: %w", err),
		}
	}

	if err := os.Rename(tmpPath, job.OutputPath); err != nil {
		os.Remove(tmpPath) // cleanup on error
		return Result{
			Job:      job,
			Status:   StatusFailed,
			Duration: time.Since(start),
			Error:    fmt.Errorf("atomic rename: %w", err),
		}
	}

	return Result{
		Job:            job,
		Status:         StatusComplete,
		BytesExtracted: len(extraction.Text),
		TotalPages:     extraction.TotalPages,
		OCRPages:       extraction.OCRPages,
		EmptyPages:     extraction.EmptyPages,
		Duration:       time.Since(start),
	}
}
