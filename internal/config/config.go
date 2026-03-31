package config

import (
	"flag"
	"fmt"
	"os"
	"runtime"
)

// Config holds all CLI configuration.
type Config struct {
	SourceDir   string
	DestDir     string
	Workers     int
	PageWorkers int
	MaxFileSize int64
	OCREnabled  bool
	OCRLanguage string
	OCRDpi      int
	Verbose     bool
	JSONOutput  bool
	Overwrite   bool
	DryRun      bool
	Version     bool
	Unsafe        bool     // bypass Docker sandbox, run directly on host
	PreserveNames bool     // keep original filenames (don't sanitize)
	SkipExisting  bool     // skip PDFs whose output .txt already exists
	Files         []string // positional file arguments
}

// DefaultWorkers returns the optimal file-level worker count.
func DefaultWorkers() int {
	n := runtime.NumCPU()
	if n < 1 {
		return 1
	}
	return n
}

// DefaultPageWorkers returns the optimal page-level worker count.
func DefaultPageWorkers() int {
	n := runtime.NumCPU() / 2
	if n < 1 {
		return 1
	}
	if n > 4 {
		return 4
	}
	return n
}

// ParseArgs parses command-line arguments into a Config.
func ParseArgs(args []string) (*Config, error) {
	fs := flag.NewFlagSet("pdf2txt", flag.ContinueOnError)
	cfg := &Config{}

	fs.StringVar(&cfg.SourceDir, "source", "", "Source directory containing PDFs")
	fs.StringVar(&cfg.DestDir, "dest", "", "Destination directory for text output")
	fs.IntVar(&cfg.Workers, "workers", DefaultWorkers(), "Number of file-level workers")
	fs.IntVar(&cfg.PageWorkers, "page-workers", DefaultPageWorkers(), "Number of page-level workers per file")

	var maxSizeMB int
	fs.IntVar(&maxSizeMB, "max-size", 1024, "Maximum file size in MB (default 1024)")

	fs.BoolVar(&cfg.OCREnabled, "ocr", true, "Enable OCR fallback for scanned pages")
	fs.StringVar(&cfg.OCRLanguage, "ocr-lang", "eng", "Tesseract OCR language")
	fs.IntVar(&cfg.OCRDpi, "ocr-dpi", 300, "DPI for OCR page rendering")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")
	fs.BoolVar(&cfg.JSONOutput, "json", false, "JSON output format")
	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "Overwrite existing output files")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "List files without processing")
	fs.BoolVar(&cfg.Unsafe, "unsafe", false, "Bypass Docker sandbox — run directly on host (NOT RECOMMENDED)")
	fs.BoolVar(&cfg.PreserveNames, "preserve-names", false, "Keep original filenames (default: sanitize spaces, parens, duplicates)")
	fs.BoolVar(&cfg.SkipExisting, "skip-existing", false, "Skip PDFs whose output .txt already exists")
	fs.BoolVar(&cfg.Version, "version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	cfg.MaxFileSize = int64(maxSizeMB) * 1024 * 1024
	cfg.Files = fs.Args()

	return cfg, nil
}

// Validate checks that the config has all required fields.
func (c *Config) Validate() error {
	if c.Version {
		return nil
	}

	// Determine source: --source flag, positional args, or stdin
	if c.SourceDir == "" && len(c.Files) == 0 {
		// Check if stdin has data
		stat, _ := os.Stdin.Stat()
		if stat.Mode()&os.ModeCharDevice != 0 {
			return fmt.Errorf("no input specified: use --source DIR, provide files as arguments, or pipe via stdin")
		}
	}

	if c.DestDir == "" {
		return fmt.Errorf("--dest is required")
	}

	if c.Workers < 1 {
		return fmt.Errorf("--workers must be >= 1")
	}
	if c.PageWorkers < 1 {
		return fmt.Errorf("--page-workers must be >= 1")
	}
	if c.MaxFileSize < 1 {
		return fmt.Errorf("--max-size must be >= 1")
	}

	return nil
}
