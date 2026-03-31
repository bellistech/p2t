package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/unheaded/pdf2txt/internal/pdfutil"
)

// ScanDirectory finds all PDFs in srcDir and creates Jobs targeting dstDir.
// Skips symlinks, non-PDF files, hidden files, and files exceeding maxSize.
// If cleanNames is true, output filenames are sanitized (spaces, parens, duplicates removed).
// If skipExisting is true, PDFs whose output .txt already exists are skipped.
func ScanDirectory(srcDir, dstDir string, maxSize int64, cleanNames, skipExisting bool) ([]Job, error) {
	srcDir = filepath.Clean(srcDir)
	dstDir = filepath.Clean(dstDir)

	info, err := os.Stat(srcDir)
	if err != nil {
		return nil, fmt.Errorf("source directory: %w", err)
	}

	// If srcDir is a single file, treat it directly
	if !info.IsDir() {
		return scanSingleFile(srcDir, dstDir, maxSize, cleanNames, skipExisting)
	}

	var jobs []Job

	err = filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors, continue walking
		}

		// Skip hidden files/directories
		name := d.Name()
		if strings.HasPrefix(name, ".") && name != "." {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		// Skip non-PDF files
		if !strings.EqualFold(filepath.Ext(name), ".pdf") {
			return nil
		}

		// Validate the PDF
		if err := pdfutil.ValidatePDF(path, maxSize); err != nil {
			return nil // skip invalid files
		}

		outPath, err := sanitizeOutput(path, srcDir, dstDir, cleanNames)
		if err != nil {
			return nil // skip unsafe paths
		}

		// Skip if output already exists
		if skipExisting {
			if _, statErr := os.Stat(outPath); statErr == nil {
				return nil
			}
		}

		jobs = append(jobs, Job{
			InputPath:  path,
			OutputPath: outPath,
			MaxSize:    maxSize,
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walk directory: %w", err)
	}

	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].InputPath < jobs[j].InputPath
	})

	return jobs, nil
}

func scanSingleFile(path, dstDir string, maxSize int64, cleanNames, skipExisting bool) ([]Job, error) {
	srcDir := filepath.Dir(path)
	outPath, err := sanitizeOutput(path, srcDir, dstDir, cleanNames)
	if err != nil {
		return nil, fmt.Errorf("sanitize output path: %w", err)
	}

	// Skip if output already exists
	if skipExisting {
		if _, statErr := os.Stat(outPath); statErr == nil {
			return []Job{}, nil
		}
	}

	return []Job{{
		InputPath:  path,
		OutputPath: outPath,
		MaxSize:    maxSize,
	}}, nil
}

func sanitizeOutput(inputPath, srcDir, dstDir string, cleanNames bool) (string, error) {
	if cleanNames {
		return pdfutil.SanitizeOutputPathClean(inputPath, srcDir, dstDir)
	}
	return pdfutil.SanitizeOutputPath(inputPath, srcDir, dstDir)
}
