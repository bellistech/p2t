package pdfutil

import (
	"fmt"
	"io"
	"os"
)

var pdfMagic = []byte("%PDF")

// ValidatePDF checks that a file is a regular, non-symlink PDF within size limits.
// BlackMage hardening: reject symlinks, non-PDF files, oversized files, directories.
func ValidatePDF(path string, maxBytes int64) error {
	if path == "" {
		return ErrEmptyPath
	}

	// Lstat to detect symlinks (don't follow them — T3)
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat %q: %w", path, err)
	}

	// Reject symlinks (BlackMage T3)
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("rejecting symlink: %q", path)
	}

	// Reject directories
	if info.IsDir() {
		return fmt.Errorf("path is a directory: %q", path)
	}

	// Reject non-regular files
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %q", path)
	}

	// Check size limit (BlackMage T4)
	if info.Size() > maxBytes {
		return fmt.Errorf("file too large: %d bytes > %d max", info.Size(), maxBytes)
	}

	if info.Size() == 0 {
		return fmt.Errorf("empty file: %q", path)
	}

	// Check PDF magic bytes (BlackMage T1)
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %q: %w", path, err)
	}
	defer f.Close()

	header := make([]byte, 4)
	if _, err := io.ReadFull(f, header); err != nil {
		return fmt.Errorf("read header: %w", err)
	}

	if string(header) != string(pdfMagic) {
		return fmt.Errorf("%w: magic bytes %q (expected %%PDF)", ErrNotPDF, header)
	}

	return nil
}
