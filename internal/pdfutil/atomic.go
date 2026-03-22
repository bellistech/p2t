package pdfutil

import (
	"fmt"
	"os"
)

// AtomicWriteFile writes data to a file atomically.
// Writes to a .tmp file first, syncs, then renames.
// This prevents partial/corrupt output files (BlackMage T6).
func AtomicWriteFile(path string, data []byte, perm os.FileMode) error {
	tmpPath := path + ".tmp"

	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()

	// If any step failed, clean up and return error
	if writeErr != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("write: %w", writeErr)
	}
	if syncErr != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("sync: %w", syncErr)
	}
	if closeErr != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close: %w", closeErr)
	}

	// Atomic rename
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("rename: %w", err)
	}

	return nil
}
