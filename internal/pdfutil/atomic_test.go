package pdfutil

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestAtomicWriteFile_Success(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	data := []byte("hello world")

	if err := AtomicWriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Errorf("got %q, want %q", got, data)
	}

	// Verify no .tmp file left
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Error("temp file should not exist after successful write")
	}
}

func TestAtomicWriteFile_Overwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")

	os.WriteFile(path, []byte("old"), 0644)

	if err := AtomicWriteFile(path, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}

	got, _ := os.ReadFile(path)
	if string(got) != "new" {
		t.Errorf("got %q, want new", got)
	}
}

func TestAtomicWriteFile_ConcurrentDifferentFiles(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			path := filepath.Join(dir, "file"+string(rune('0'+n))+".txt")
			data := []byte("data")
			if err := AtomicWriteFile(path, data, 0644); err != nil {
				t.Errorf("concurrent write %d failed: %v", n, err)
			}
		}(i)
	}

	wg.Wait()
}

func TestAtomicWriteFile_InvalidPath(t *testing.T) {
	err := AtomicWriteFile("/nonexistent/dir/file.txt", []byte("data"), 0644)
	if err == nil {
		t.Fatal("expected error for invalid path")
	}

	// Should not leave .tmp file
	if _, err := os.Stat("/nonexistent/dir/file.txt.tmp"); !os.IsNotExist(err) {
		t.Error("should not leave orphan tmp file")
	}
}
