# pdf2txt — High-Performance PDF to Text Converter

A multi-threaded, memory-safe Go CLI that converts PDFs to plain text via worker pool, with OCR fallback, streaming page extraction, bounded memory, and structured error reporting.

## Features

- **Multi-threaded**: File-level and page-level parallelism via goroutine worker pools
- **OCR fallback**: Automatic Tesseract OCR for scanned/image-only pages
- **Memory safe**: Bounded worker count, resource limits on child processes
- **Atomic writes**: No orphan files on crash or cancellation (`.tmp` → `rename`)
- **Security hardened**: PDF magic validation, symlink rejection, path traversal prevention, no shell injection
- **Graceful shutdown**: SIGINT/SIGTERM handling with drain
- **Multiple input modes**: Directory, file list, glob, positional args, stdin pipe
- **Structured output**: Verbose human output or JSON for machine consumption
- **Zero external Go dependencies**: stdlib only

## Requirements

- Go 1.22+ (build only)
- `pdftotext` / `pdfinfo` (poppler-utils)
- `pdftoppm` (poppler-utils, for OCR rendering)
- `tesseract` (tesseract-ocr, optional — for OCR fallback)

```bash
# Ubuntu/Debian
sudo apt-get install poppler-utils tesseract-ocr tesseract-ocr-eng

# macOS
brew install poppler tesseract
```

## Installation

```bash
git clone https://github.com/unheaded/pdf2txt.git
cd pdf2txt
make build
# Binary at bin/pdf2txt
```

## Usage

```bash
# Directory of PDFs
pdf2txt --source /path/to/pdfs/ --dest /path/to/output/

# Single file
pdf2txt --dest ./output/ document.pdf

# Multiple files
pdf2txt --dest ./output/ file1.pdf file2.pdf file3.pdf

# Pipe from find
find /docs -name "*.pdf" | pdf2txt --dest ./output/

# With options
pdf2txt --source ./docs/ --dest ./text/ \
  --workers 8 \
  --page-workers 4 \
  --max-size 512 \
  --ocr-lang eng \
  --verbose

# Dry run (list files without processing)
pdf2txt --source ./docs/ --dest ./text/ --dry-run

# JSON output
pdf2txt --source ./docs/ --dest ./text/ --json
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--source` | | Source directory containing PDFs |
| `--dest` | | Destination directory for text output (required) |
| `--workers` | NumCPU | File-level worker count |
| `--page-workers` | NumCPU/2 (max 4) | Page-level workers per file |
| `--max-size` | 1024 | Maximum file size in MB |
| `--ocr` | true | Enable OCR fallback |
| `--ocr-lang` | eng | Tesseract language |
| `--ocr-dpi` | 300 | DPI for OCR rendering |
| `--verbose` | false | Verbose progress output |
| `--json` | false | JSON structured output |
| `--overwrite` | false | Overwrite existing files |
| `--dry-run` | false | List files without processing |
| `--version` | | Print version |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | All files processed successfully |
| 1 | Partial success (some files failed) |
| 2 | Total failure (no files processed) |
| 3 | Configuration error |

## Performance

- Text-only PDF: ~6ms per page extraction
- OCR page: ~2-5s per page (Tesseract dependent)
- Parallelism: File-level + page-level for maximum throughput
- Memory: Bounded by worker count, stream per-page

## Testing

```bash
make test          # All tests
make test-race     # With race detection
make test-coverage # Coverage report
make bench         # Benchmarks
```

## License

MIT
