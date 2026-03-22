package pdfutil

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// OCRPage renders a single PDF page to an image and runs Tesseract OCR on it.
// Returns the OCR'd text. Used as fallback when pdftotext yields empty text.
func OCRPage(ctx context.Context, pdfPath string, pageNum int) ([]byte, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if pdfPath == "" {
		return nil, ErrEmptyPath
	}
	if pageNum < 1 {
		return nil, fmt.Errorf("invalid page number: %d (must be >= 1)", pageNum)
	}

	tmpDir, err := os.MkdirTemp("", "pdf2txt-ocr-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Render page to PNG using pdftoppm
	imgPrefix := filepath.Join(tmpDir, "page")
	pageStr := fmt.Sprintf("%d", pageNum)
	renderCmd := exec.CommandContext(ctx, "pdftoppm",
		"-f", pageStr,
		"-l", pageStr,
		"-r", "300",
		"-png",
		pdfPath,
		imgPrefix,
	)
	ApplyLimitsToExtraction(renderCmd)

	var renderStderr bytes.Buffer
	renderCmd.Stderr = &renderStderr

	if err := renderCmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftoppm page %d failed: %w (stderr: %s)",
			pageNum, err, renderStderr.String())
	}

	// Find the generated PNG (pdftoppm adds page number suffix)
	matches, err := filepath.Glob(imgPrefix + "*.png")
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("no rendered image found for page %d", pageNum)
	}

	// Run Tesseract OCR on the image
	var ocrStdout, ocrStderr bytes.Buffer
	ocrCmd := exec.CommandContext(ctx, "tesseract",
		matches[0],
		"stdout",
	)
	ApplyLimitsToExtraction(ocrCmd)
	ocrCmd.Stdout = &ocrStdout
	ocrCmd.Stderr = &ocrStderr

	if err := ocrCmd.Run(); err != nil {
		return nil, fmt.Errorf("tesseract page %d failed: %w (stderr: %s)",
			pageNum, err, ocrStderr.String())
	}

	return ocrStdout.Bytes(), nil
}
