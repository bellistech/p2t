package pdfutil

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

var (
	ErrNilContext = errors.New("nil context")
	ErrEmptyPath  = errors.New("empty file path")
	ErrNotPDF     = errors.New("file does not appear to be a PDF")
	ErrPdfinfo    = errors.New("pdfinfo failed")
)

// GetPageCount returns the number of pages in a PDF file.
// Uses pdfinfo from poppler-utils.
func GetPageCount(ctx context.Context, path string) (int, error) {
	if ctx == nil {
		return 0, ErrNilContext
	}
	if path == "" {
		return 0, ErrEmptyPath
	}

	cmd := exec.CommandContext(ctx, "pdfinfo", path)
	ApplyLimitsToExtraction(cmd)
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrPdfinfo, err)
	}

	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "Pages:") {
			parts := strings.Fields(line)
			if len(parts) < 2 {
				return 0, fmt.Errorf("malformed pdfinfo output: %q", line)
			}
			count, err := strconv.Atoi(parts[1])
			if err != nil {
				return 0, fmt.Errorf("invalid page count %q: %w", parts[1], err)
			}
			if count < 0 {
				return 0, fmt.Errorf("negative page count: %d", count)
			}
			return count, nil
		}
	}

	return 0, fmt.Errorf("page count not found in pdfinfo output")
}
