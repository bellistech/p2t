package pdfutil

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// ExtractPageText extracts text from a single page of a PDF.
// Uses pdftotext -f pageNum -l pageNum for page-level extraction.
func ExtractPageText(ctx context.Context, path string, pageNum int) ([]byte, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if path == "" {
		return nil, ErrEmptyPath
	}
	if pageNum < 1 {
		return nil, fmt.Errorf("invalid page number: %d (must be >= 1)", pageNum)
	}

	pageStr := fmt.Sprintf("%d", pageNum)

	cmd := exec.CommandContext(ctx, "pdftotext",
		"-f", pageStr,
		"-l", pageStr,
		"-enc", "UTF-8",
		"-eol", "unix",
		path,
		"-",
	)
	ApplyLimitsToExtraction(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftotext page %d failed: %w (stderr: %s)",
			pageNum, err, stderr.String())
	}

	return stdout.Bytes(), nil
}

// ExtractAllText extracts text from entire PDF at once.
// Use for small PDFs where page-level parallelism isn't needed.
func ExtractAllText(ctx context.Context, path string) ([]byte, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if path == "" {
		return nil, ErrEmptyPath
	}

	cmd := exec.CommandContext(ctx, "pdftotext",
		"-enc", "UTF-8",
		"-eol", "unix",
		path,
		"-",
	)
	ApplyLimitsToExtraction(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftotext failed: %w (stderr: %s)", err, stderr.String())
	}

	return stdout.Bytes(), nil
}
