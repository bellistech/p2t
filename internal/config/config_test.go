package config

import (
	"testing"
)

func TestParseArgs_Defaults(t *testing.T) {
	cfg, err := ParseArgs([]string{"--source", "/src", "--dest", "/dst"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SourceDir != "/src" {
		t.Errorf("source = %q, want /src", cfg.SourceDir)
	}
	if cfg.DestDir != "/dst" {
		t.Errorf("dest = %q, want /dst", cfg.DestDir)
	}
	if cfg.Workers < 1 {
		t.Errorf("workers = %d, want >= 1", cfg.Workers)
	}
	if !cfg.OCREnabled {
		t.Error("ocr should default to true")
	}
	if cfg.OCRLanguage != "eng" {
		t.Errorf("ocr-lang = %q, want eng", cfg.OCRLanguage)
	}
	if cfg.OCRDpi != 300 {
		t.Errorf("ocr-dpi = %d, want 300", cfg.OCRDpi)
	}
	if cfg.Verbose {
		t.Error("verbose should default to false")
	}
	if cfg.JSONOutput {
		t.Error("json should default to false")
	}
	if cfg.DryRun {
		t.Error("dry-run should default to false")
	}
}

func TestParseArgs_AllFlags(t *testing.T) {
	cfg, err := ParseArgs([]string{
		"--source", "/src",
		"--dest", "/dst",
		"--workers", "4",
		"--page-workers", "2",
		"--max-size", "512",
		"--ocr=false",
		"--ocr-lang", "deu",
		"--ocr-dpi", "150",
		"--verbose",
		"--json",
		"--overwrite",
		"--dry-run",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Workers != 4 {
		t.Errorf("workers = %d, want 4", cfg.Workers)
	}
	if cfg.PageWorkers != 2 {
		t.Errorf("page-workers = %d, want 2", cfg.PageWorkers)
	}
	if cfg.MaxFileSize != 512*1024*1024 {
		t.Errorf("max-size = %d, want %d", cfg.MaxFileSize, 512*1024*1024)
	}
	if cfg.OCREnabled {
		t.Error("ocr should be false")
	}
	if cfg.OCRLanguage != "deu" {
		t.Errorf("ocr-lang = %q, want deu", cfg.OCRLanguage)
	}
	if cfg.OCRDpi != 150 {
		t.Errorf("ocr-dpi = %d, want 150", cfg.OCRDpi)
	}
	if !cfg.Verbose {
		t.Error("verbose should be true")
	}
	if !cfg.JSONOutput {
		t.Error("json should be true")
	}
	if !cfg.DryRun {
		t.Error("dry-run should be true")
	}
}

func TestParseArgs_PositionalFiles(t *testing.T) {
	cfg, err := ParseArgs([]string{"--dest", "/dst", "file1.pdf", "file2.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Files) != 2 {
		t.Errorf("files = %d, want 2", len(cfg.Files))
	}
}

func TestParseArgs_Version(t *testing.T) {
	cfg, err := ParseArgs([]string{"--version"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Version {
		t.Error("version should be true")
	}
	// Version flag should skip validation
	if err := cfg.Validate(); err != nil {
		t.Errorf("validate should pass for version flag: %v", err)
	}
}

func TestValidate_MissingDest(t *testing.T) {
	cfg, _ := ParseArgs([]string{"--source", "/src"})
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing --dest")
	}
}

func TestValidate_MissingSource(t *testing.T) {
	cfg, _ := ParseArgs([]string{"--dest", "/dst"})
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing source")
	}
}

func TestValidate_InvalidWorkers(t *testing.T) {
	cfg, _ := ParseArgs([]string{"--source", "/src", "--dest", "/dst", "--workers", "0"})
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for 0 workers")
	}
}

func TestDefaultWorkers(t *testing.T) {
	w := DefaultWorkers()
	if w < 1 {
		t.Errorf("DefaultWorkers() = %d, want >= 1", w)
	}
}

func TestDefaultPageWorkers(t *testing.T) {
	pw := DefaultPageWorkers()
	if pw < 1 {
		t.Errorf("DefaultPageWorkers() = %d, want >= 1", pw)
	}
	if pw > 4 {
		t.Errorf("DefaultPageWorkers() = %d, want <= 4", pw)
	}
}
