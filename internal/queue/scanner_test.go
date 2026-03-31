package queue

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectory_FindsPDFs(t *testing.T) {
	// testdata/ has test-simple.pdf
	srcDir, _ := filepath.Abs("../../testdata")
	if _, err := os.Stat(srcDir); err != nil {
		t.Skip("testdata not found")
	}

	jobs, err := ScanDirectory(srcDir, t.TempDir(), 1<<30, false, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) < 1 {
		t.Error("expected at least 1 PDF job")
	}
}

func TestScanDirectory_SkipsNonPDF(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "data.csv"), []byte("a,b,c"), 0644)

	jobs, err := ScanDirectory(tmpDir, t.TempDir(), 1<<30, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs for non-PDF files, got %d", len(jobs))
	}
}

func TestScanDirectory_SkipsHidden(t *testing.T) {
	tmpDir := t.TempDir()
	hiddenDir := filepath.Join(tmpDir, ".hidden")
	os.MkdirAll(hiddenDir, 0755)
	// Copy test PDF into hidden dir
	data, _ := os.ReadFile(findTestPDF(t))
	os.WriteFile(filepath.Join(hiddenDir, "secret.pdf"), data, 0644)

	jobs, err := ScanDirectory(tmpDir, t.TempDir(), 1<<30, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs (hidden dir skipped), got %d", len(jobs))
	}
}

func TestScanDirectory_SkipsSymlinks(t *testing.T) {
	pdf := findTestPDF(t)
	tmpDir := t.TempDir()
	link := filepath.Join(tmpDir, "link.pdf")
	os.Symlink(pdf, link)

	jobs, err := ScanDirectory(tmpDir, t.TempDir(), 1<<30, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs (symlinks rejected), got %d", len(jobs))
	}
}

func TestScanDirectory_EmptyDir(t *testing.T) {
	jobs, err := ScanDirectory(t.TempDir(), t.TempDir(), 1<<30, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs for empty dir, got %d", len(jobs))
	}
}

func TestScanDirectory_NonexistentDir(t *testing.T) {
	_, err := ScanDirectory("/nonexistent/dir", t.TempDir(), 1<<30, false, false)
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

func TestScanDirectory_SingleFile(t *testing.T) {
	pdf := findTestPDF(t)
	jobs, err := ScanDirectory(pdf, t.TempDir(), 1<<30, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Errorf("expected 1 job for single file, got %d", len(jobs))
	}
}

func TestScanDirectory_MaxSizeFilter(t *testing.T) {
	srcDir, _ := filepath.Abs("../../testdata")
	if _, err := os.Stat(srcDir); err != nil {
		t.Skip("testdata not found")
	}

	// Set max to 1 byte — should skip all files
	jobs, err := ScanDirectory(srcDir, t.TempDir(), 1, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs (max size 1 byte), got %d", len(jobs))
	}
}
