package pdfutil

import (
	"fmt"
	"path/filepath"
	"strings"
)

// SanitizeOutputPath computes a safe output path for a given input PDF.
// Maps srcDir/relative/path.pdf → dstDir/relative/path.txt
// Rejects path traversal attempts (BlackMage T2).
func SanitizeOutputPath(inputPath, srcDir, dstDir string) (string, error) {
	if inputPath == "" || srcDir == "" || dstDir == "" {
		return "", fmt.Errorf("empty path argument")
	}

	inputPath = filepath.Clean(inputPath)
	srcDir = filepath.Clean(srcDir)
	dstDir = filepath.Clean(dstDir)

	rel, err := filepath.Rel(srcDir, inputPath)
	if err != nil {
		return "", fmt.Errorf("cannot compute relative path: %w", err)
	}

	// Reject path traversal (BlackMage T2)
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path traversal detected: %q is outside %q", inputPath, srcDir)
	}

	// Change extension to .txt
	ext := filepath.Ext(rel)
	if ext != "" {
		rel = rel[:len(rel)-len(ext)]
	}
	rel = rel + ".txt"

	return filepath.Join(dstDir, rel), nil
}
