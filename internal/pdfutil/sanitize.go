package pdfutil

import (
	"fmt"
	"path/filepath"
	"regexp"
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

var (
	multiUnderscore = regexp.MustCompile(`_+`)
	trailingUnderscore = regexp.MustCompile(`_+\.`)
)

// CleanFilename sanitizes a filename for clean output.
// Replaces spaces with underscores, removes parens and their contents
// like " (1)" or " copy", collapses runs of underscores.
func CleanFilename(name string) string {
	ext := filepath.Ext(name)
	base := name[:len(name)-len(ext)]

	// Remove macOS-style duplicate suffixes: " (1)", " (2)", " copy"
	base = regexp.MustCompile(`\s*\(\d+\)`).ReplaceAllString(base, "")
	base = regexp.MustCompile(`(?i)\s+copy$`).ReplaceAllString(base, "")

	// Replace spaces and hyphens-surrounded-by-spaces with underscores
	base = strings.ReplaceAll(base, " - ", "_")
	base = strings.ReplaceAll(base, " ", "_")

	// Collapse multiple underscores
	base = multiUnderscore.ReplaceAllString(base, "_")

	// Trim leading/trailing underscores
	base = strings.Trim(base, "_")

	if base == "" {
		base = "output"
	}

	return base + ext
}

// SanitizeOutputPathClean is like SanitizeOutputPath but also cleans the filename.
func SanitizeOutputPathClean(inputPath, srcDir, dstDir string) (string, error) {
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

	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path traversal detected: %q is outside %q", inputPath, srcDir)
	}

	// Clean the filename
	dir := filepath.Dir(rel)
	base := filepath.Base(rel)
	base = CleanFilename(base)

	// Change extension to .txt
	ext := filepath.Ext(base)
	if ext != "" {
		base = base[:len(base)-len(ext)]
	}
	base = base + ".txt"

	if dir == "." {
		rel = base
	} else {
		rel = filepath.Join(dir, base)
	}

	return filepath.Join(dstDir, rel), nil
}
