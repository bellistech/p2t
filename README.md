# pdf2txt

**High-Performance PDF to Plain Text Converter**

Version 1.0.0 | Go 1.22+ | Zero External Dependencies | MIT License

---

## 1. Abstract

`pdf2txt` is a multi-threaded command-line tool that extracts text from
Portable Document Format (PDF) files [ISO 32000-2:2020] and writes UTF-8
[RFC 3629] plain text output. It provides page-level parallel extraction via
`pdftotext(1)` with automatic Tesseract OCR fallback for scanned or
image-only pages.

By default, all PDF processing runs inside a hardened Docker container with
no network access, a read-only filesystem, and dropped capabilities —
ensuring that malicious PDFs cannot compromise the host system.

## 2. Status of This Document

This document describes the `pdf2txt` tool as shipped in version 1.0.0.
Conformance requirements use the key words defined in BCP 14 [RFC 2119]
[RFC 8174].

## 3. Table of Contents

- [4. Requirements](#4-requirements)
- [5. Installation](#5-installation)
- [6. Synopsis](#6-synopsis)
- [7. Security Model](#7-security-model)
- [8. Options Reference](#8-options-reference)
- [9. Input Modes](#9-input-modes)
- [10. Output Specification](#10-output-specification)
- [11. Exit Codes](#11-exit-codes)
- [12. Examples](#12-examples)
- [13. Architecture](#13-architecture)
- [14. Performance Characteristics](#14-performance-characteristics)
- [15. Testing](#15-testing)
- [16. Man Page](#16-man-page)
- [17. Project Structure](#17-project-structure)
- [18. Standards Conformance](#18-standards-conformance)
- [19. License](#19-license)
- [20. References](#20-references)

## 4. Requirements

### 4.1. Runtime — Docker Sandbox Mode (Default)

| Component | Version | Purpose |
|-----------|---------|---------|
| Docker Engine | 20.10+ | Container runtime for sandboxed execution |

All other dependencies (poppler-utils, tesseract-ocr) are bundled inside
the Docker image. No host-side PDF tools are required.

### 4.2. Runtime — Unsafe Mode (`--unsafe`)

| Component | Version | Purpose |
|-----------|---------|---------|
| `pdftotext` | poppler 0.86+ | Text extraction from PDF |
| `pdfinfo` | poppler 0.86+ | Page count retrieval |
| `pdftoppm` | poppler 0.86+ | Page rendering for OCR |
| `tesseract` | 4.0+ | OCR fallback (optional) |

```bash
# Ubuntu / Debian
sudo apt-get install poppler-utils tesseract-ocr tesseract-ocr-eng

# macOS
brew install poppler tesseract

# Alpine (used in Docker image)
apk add poppler-utils tesseract-ocr tesseract-ocr-data-eng
```

### 4.3. Build

| Component | Version | Notes |
|-----------|---------|-------|
| Go | 1.22+ | stdlib only; zero external Go module dependencies |

## 5. Installation

### 5.1. Build from Source

```bash
git clone https://github.com/bellistech/pdf2txt.git
cd pdf2txt
make build                  # Native binary at bin/pdf2txt
docker build -t pdf2txt .   # Docker image for sandboxed execution
```

### 5.2. Cross-Compile

```bash
GOOS=linux  GOARCH=amd64 make build   # Linux x86_64
GOOS=linux  GOARCH=arm64 make build   # Linux ARM64
GOOS=darwin GOARCH=arm64 make build   # macOS Apple Silicon
GOOS=darwin GOARCH=amd64 make build   # macOS Intel
```

### 5.3. Install Man Page

```bash
sudo cp doc/pdf2txt.1 /usr/local/share/man/man1/
sudo mandb
man pdf2txt
```

## 6. Synopsis

```
pdf2txt --source DIR --dest DIR [OPTIONS]
pdf2txt --dest DIR FILE [FILE...]
pdf2txt --unsafe --dest DIR < filelist.txt
pdf2txt --version | --help
```

All invocations REQUIRE the `--dest` flag. The `--source` flag or
positional file arguments provide input.

## 7. Security Model

### 7.1. Docker Sandbox (Default)

All PDF processing runs inside a hardened Docker container. The following
isolation properties are enforced:

| Property | Mechanism | Threat Mitigated |
|----------|-----------|------------------|
| No network | `--network=none` | Data exfiltration, C2 callback |
| Read-only FS | `--read-only` | Persistent malware installation |
| No capabilities | `--cap-drop=ALL` | Privilege escalation |
| No privilege gain | `--security-opt=no-new-privileges` | setuid/setgid exploitation |
| Memory limit | `--memory=2g` | OOM-based denial of service |
| CPU limit | `--cpus=4` | CPU-based denial of service |
| PID limit | `--pids-limit=100` | Fork bomb attacks |
| Input read-only | `-v source:/input:ro` | Source file modification |
| Ephemeral | `--rm` | Persistent compromise across runs |
| Non-root user | `USER pdf2txt` | Root privilege abuse |
| tmpfs /tmp | `noexec,nosuid` | Executable payload staging |

### 7.2. Input Validation

All input files are validated before processing:

1. **Magic bytes**: First 4 bytes MUST be `%PDF` [ISO 32000-2 §7.5.2].
2. **Symlink rejection**: `lstat(2)` used; symlinks are rejected.
3. **Path traversal**: `filepath.Rel` + `..` prefix check.
4. **Size limit**: Configurable via `--max-size` (default 1 GB).
5. **Regular file**: Directories, devices, pipes, and sockets are rejected.

### 7.3. Process Isolation

Child processes (`pdftotext`, `pdftoppm`, `tesseract`) execute via
`exec.CommandContext` with:

- Arguments passed as string arrays (no shell interpolation)
- Context-based timeouts (cancellation propagated)
- `Pdeathsig=SIGKILL` on Linux (child dies when parent dies)

### 7.4. Atomic Output

Output files are written atomically to prevent partial or corrupt files:

```
write(path.tmp) → fsync(fd) → rename(path.tmp, path)
```

On failure at any step, the `.tmp` file is removed. No orphan files.

## 8. Options Reference

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--source` | string | | Source directory containing PDF files |
| `--dest` | string | **(required)** | Destination directory for `.txt` output |
| `--workers` | int | `NumCPU` | File-level concurrent workers |
| `--page-workers` | int | `min(NumCPU/2, 4)` | Page-level workers per file |
| `--max-size` | int | `1024` | Maximum file size in megabytes |
| `--ocr` | bool | `true` | Enable Tesseract OCR fallback |
| `--ocr-lang` | string | `eng` | Tesseract language code (e.g., `eng+deu`) |
| `--ocr-dpi` | int | `300` | Render DPI for OCR page images |
| `--verbose` | bool | `false` | Print per-file progress to stderr |
| `--json` | bool | `false` | JSON summary report to stdout |
| `--dry-run` | bool | `false` | List files without processing |
| `--overwrite` | bool | `false` | Overwrite existing output files |
| `--preserve-names` | bool | `false` | Keep original filenames (skip sanitization) |
| `--unsafe` | bool | `false` | Bypass Docker sandbox (**NOT RECOMMENDED**) |
| `--version` | bool | | Print version and exit |
| `--help`, `-h` | | | Display help message and exit |

Help is also available via `-help`, `/?`, `/help`, and `help`.

## 9. Input Modes

### 9.1. Directory Scan

```bash
pdf2txt --source /path/to/pdfs/ --dest /output/
```

Recursively walks `--source`, collecting files matching `*.pdf`
(case-insensitive). Skips hidden files (`.` prefix), symlinks, and files
exceeding `--max-size`. Directory structure is preserved in output.

### 9.2. Positional File Arguments

```bash
pdf2txt --dest /output/ report.pdf invoice.pdf
```

Processes named files. Each file is validated individually.

### 9.3. Stdin Pipe (Requires `--unsafe`)

```bash
find /archive -name "*.pdf" -mtime -7 | pdf2txt --unsafe --dest /output/
```

Reads file paths from stdin, one per line. Not available in Docker sandbox
mode because the container's filesystem is isolated from stdin path
resolution.

## 10. Output Specification

### 10.1. Text Files

For each input `source/path/document.pdf`, a corresponding output file
`dest/path/document.txt` is created. Directory structure from the source
is preserved in the destination.

Text is encoded as UTF-8 [RFC 3629] with Unix line endings (LF, U+000A).
Pages are concatenated in order with no explicit page delimiter.

### 10.2. Filename Sanitization (Default)

Output filenames are sanitized by default:

| Input Pattern | Transformation | Example |
|---------------|---------------|---------|
| Spaces | Replaced with `_` | `my file.pdf` → `my_file.txt` |
| `" (1)"`, `" (2)"` | Removed | `doc (1).pdf` → `doc.txt` |
| `" copy"` | Removed | `doc copy.pdf` → `doc.txt` |
| `" - "` | Replaced with `_` | `A - B.pdf` → `A_B.txt` |
| Multiple `_` | Collapsed | `a___b.pdf` → `a_b.txt` |

Use `--preserve-names` to retain original filenames verbatim.

### 10.3. JSON Report (`--json`)

When `--json` is specified, a summary report conforming to RFC 8259 is
written to stdout:

```json
{
  "total_files": 58,
  "succeeded": 58,
  "failed": 0,
  "skipped": 0,
  "total_pages": 471,
  "ocr_pages": 2,
  "total_bytes": 996503,
  "duration": 13750000000,
  "errors": []
}
```

| Field | Type | Description |
|-------|------|-------------|
| `total_files` | integer | Total files submitted for processing |
| `succeeded` | integer | Files converted successfully |
| `failed` | integer | Files that encountered errors |
| `skipped` | integer | Files skipped (context cancellation) |
| `total_pages` | integer | Sum of pages across all successful files |
| `ocr_pages` | integer | Pages that required OCR fallback |
| `total_bytes` | integer | Total bytes of extracted text |
| `duration` | integer | Wall-clock duration in nanoseconds |
| `errors` | array | Per-file error entries (path + message) |

## 11. Exit Codes

| Code | Meaning | Condition |
|------|---------|-----------|
| `0` | Success | All files processed without error |
| `1` | Partial failure | At least one file succeeded, at least one failed |
| `2` | Total failure | No files could be processed |
| `3` | Configuration error | Bad arguments, missing tools, missing Docker |

## 12. Examples

### 12.1. Basic Directory Conversion

```bash
$ pdf2txt --source ~/documents/ --dest ~/text-output/
```

Converts all PDFs under `~/documents/` and writes `.txt` files to
`~/text-output/`, preserving directory structure. Runs in Docker sandbox.

### 12.2. Verbose Progress Monitoring

```bash
$ pdf2txt --source ./pdfs/ --dest ./out/ --verbose
Running in Docker sandbox (use --unsafe to bypass)
[1/58] quarterly_report.pdf
[2/58] invoice_2026_Q1.pdf
...
[58/58] cover_letter.pdf

--- Summary ---
Files: 58 total, 58 succeeded, 0 failed, 0 skipped
Pages: 471 total (2 OCR)
Bytes: 996503 extracted
Time: 13.75s
```

### 12.3. Single File

```bash
$ pdf2txt --dest ./out/ contract.pdf
```

### 12.4. Multiple Files

```bash
$ pdf2txt --dest ./out/ report.pdf slides.pdf memo.pdf
```

### 12.5. Dry Run Preview

```bash
$ pdf2txt --source ./pdfs/ --dest ./out/ --dry-run
Dry run: 58 files would be processed

  pdfs/report.pdf → out/report.txt
  pdfs/invoice.pdf → out/invoice.txt
  ...
```

### 12.6. JSON Output for CI/CD

```bash
$ pdf2txt --source ./pdfs/ --dest ./out/ --json
{
  "total_files": 58,
  "succeeded": 58,
  "failed": 0,
  ...
}
```

```bash
# Parse with jq
$ pdf2txt --source ./pdfs/ --dest ./out/ --json | jq '.succeeded'
58

# Fail CI if any files failed
$ pdf2txt --source ./pdfs/ --dest ./out/ --json | jq -e '.failed == 0'
```

### 12.7. Disable OCR for Speed

```bash
$ pdf2txt --source ./text-pdfs/ --dest ./out/ --ocr=false
```

Skips the Tesseract OCR fallback. Pages with no extractable text produce
empty output.

### 12.8. Custom Worker Configuration

```bash
$ pdf2txt --source ./pdfs/ --dest ./out/ --workers 16 --page-workers 2
```

16 files processed concurrently, each file using 2 page-level workers.
Useful for I/O-bound workloads with many small PDFs.

### 12.9. Stdin Pipe with Find

```bash
$ find /archive -name "*.pdf" -size -100M -mtime -30 \
    | pdf2txt --unsafe --dest ./recent-text/
```

Processes PDFs modified in the last 30 days, under 100 MB. Requires
`--unsafe` because stdin pipe is not available in Docker sandbox mode.

### 12.10. Keep Original Filenames

```bash
$ pdf2txt --source ./pdfs/ --dest ./out/ --preserve-names
```

Disables filename sanitization. Output filenames match input exactly
(with `.pdf` → `.txt` extension change).

### 12.11. Multi-Language OCR

```bash
$ pdf2txt --source ./multilingual/ --dest ./out/ --ocr-lang eng+deu+fra
```

Configures Tesseract for English, German, and French recognition.
Requires corresponding `tesseract-ocr-data-*` packages in the Docker
image.

### 12.12. Docker Compose

```bash
$ mkdir -p input output
$ cp *.pdf input/
$ docker compose up
```

Uses `docker-compose.yml` with all hardening flags pre-configured.

## 13. Architecture

### 13.1. Concurrency Model

```
┌────────────────────────────────────────────────────┐
│                  MAIN GOROUTINE                     │
│  Parse CLI → Walk source dir → Enqueue file jobs   │
└──────────────────────┬─────────────────────────────┘
                       │ file jobs (buffered channel)
                       ▼
┌──────────┬──────────┬──────────┬──────────┐
│ Worker 1 │ Worker 2 │ Worker 3 │ Worker N │  (--workers)
└────┬─────┴────┬─────┴────┬─────┴────┬─────┘
     │          │          │          │
     ▼          ▼          ▼          ▼
┌──────────────────────────────────────────┐
│  Per-file pipeline:                       │
│  1. ValidatePDF (magic, size, symlink)   │
│  2. GetPageCount (pdfinfo)               │
│  3. ExtractPageText × N (pdftotext)      │  ← --page-workers
│  4. OCR empty pages (pdftoppm+tesseract) │
│  5. Reassemble pages in order            │
│  6. AtomicWriteFile (.tmp→rename)        │
└──────────────────────────────────────────┘
```

### 13.2. Docker Sandbox Integration

```
┌─────────────────────────────────────────────────────┐
│  HOST                                                │
│  $ pdf2txt --source ./pdfs/ --dest ./out/           │
│     │                                                │
│     ├─ Resolves absolute paths                       │
│     ├─ Creates dest directory                        │
│     └─ exec: docker run --rm --network=none ...      │
│              -v /abs/pdfs:/input:ro                   │
│              -v /abs/out:/output:rw                   │
│              pdf2txt:latest --unsafe                  │
│                     │                                │
│  ┌───────────────────┼──────────────────────────┐    │
│  │  CONTAINER        │                          │    │
│  │  (no network, ro fs, no caps, non-root)     │    │
│  │                   ▼                          │    │
│  │  pdf2txt --unsafe --source /input            │    │
│  │          --dest /output --verbose            │    │
│  │     │                                        │    │
│  │     ├─ pdftotext → /output/*.txt             │    │
│  │     └─ tesseract (OCR fallback)              │    │
│  │                                              │    │
│  │  Container destroyed on exit (--rm)          │    │
│  └──────────────────────────────────────────────┘    │
│                                                      │
│  ./out/*.txt ← files appear via bind mount           │
└─────────────────────────────────────────────────────┘
```

## 14. Performance Characteristics

| Metric | Value | Conditions |
|--------|-------|------------|
| Text extraction | ~6 ms/page | pdftotext, text-only PDF |
| OCR extraction | ~2–5 s/page | Tesseract 5.x, 300 DPI, English |
| File throughput | 58 files / 13.75s | 471 pages, Docker sandbox, 12 workers |
| Memory | ~2 KB/page buffered | Plus pdftotext/tesseract child process memory |
| Binary size | 2.2 MB | Statically linked, stripped (`-s -w`) |
| Docker image | 80 MB | Alpine 3.21 + poppler + tesseract |

Worker counts are auto-tuned: `--workers` defaults to `runtime.NumCPU()`,
`--page-workers` defaults to `min(NumCPU/2, 4)`.

**Amdahl's Law considerations**: Text extraction is I/O-bound (process
spawn overhead dominates). OCR is CPU-bound. For large OCR workloads,
increase `--page-workers`. For many small text PDFs, increase `--workers`.

## 15. Testing

```bash
make test            # All unit/integration tests
make test-race       # Tests with Go race detector
make test-coverage   # Coverage report (target: ≥80%)
make bench           # Performance benchmarks

# Docker sandbox fuzz testing (18 malformed PDFs)
go test -v -timeout=10m ./test/dockerfuzz/

# Go fuzz testing (ValidatePDF, ExtractPageText)
go test -fuzz=FuzzValidatePDF -fuzztime=30s ./internal/pdfutil/
go test -fuzz=FuzzExtractPageText -fuzztime=30s ./internal/pdfutil/
```

### 15.1. Test Coverage

| Package | Coverage |
|---------|----------|
| `internal/queue` | 90.5% |
| `internal/pdfutil` | 82.8% |
| `internal/config` | 78.6% |
| `cmd/pdf2txt` | 71.7% |
| **Total** | **81.2%** |

### 15.2. Docker Fuzz Corpus

The `test/dockerfuzz/` suite generates 18 categories of malformed PDFs and
runs each through the full Docker sandbox pipeline:

| Category | Purpose |
|----------|---------|
| Truncated PDF | Parser crash on unexpected EOF |
| Garbage bytes | Magic byte rejection |
| Null bytes | Binary safety |
| Huge page count | Resource exhaustion |
| Deep nesting | Stack overflow in poppler |
| Circular xref | Infinite loop detection |
| Oversize stream | Length mismatch handling |
| Embedded JavaScript | JS execution prevention |
| Password-protected | Graceful rejection |
| Malformed xref | Parser robustness |
| Zip bomb (FlateDecode) | Memory limit enforcement |
| Binary noise + PDF header | Validation bypass attempt |

All 18 categories pass: zero panics, zero escapes, zero zombie containers.

## 16. Man Page

A troff-format manual page is provided at `doc/pdf2txt.1`.

```bash
# View locally
man ./doc/pdf2txt.1

# Install system-wide
sudo cp doc/pdf2txt.1 /usr/local/share/man/man1/
sudo mandb
man pdf2txt
```

## 17. Project Structure

```
pdf2txt/
├── cmd/pdf2txt/
│   ├── main.go                 # Entry point, Docker sandbox launcher
│   └── main_test.go            # CLI integration tests
├── internal/
│   ├── config/
│   │   ├── config.go           # CLI flag parsing and validation
│   │   └── workers.go          # Auto-tuned worker count
│   ├── pdfutil/
│   │   ├── pagecount.go        # pdfinfo wrapper
│   │   ├── extract.go          # pdftotext wrapper (per-page + full)
│   │   ├── parallel.go         # Multi-worker page extraction
│   │   ├── ocr.go              # pdftoppm + tesseract pipeline
│   │   ├── validate.go         # PDF input validation
│   │   ├── sanitize.go         # Path sanitization + filename cleaning
│   │   ├── atomic.go           # Atomic file writes
│   │   ├── limits.go           # Child process resource limits
│   │   ├── limits_linux.go     # Linux-specific Pdeathsig
│   │   └── limits_other.go     # Non-Linux stub
│   └── queue/
│       ├── types.go            # Job, Result, Report types
│       ├── pool.go             # Bounded worker pool
│       ├── scanner.go          # Directory walker + file discovery
│       ├── processor.go        # Per-file processing pipeline
│       └── report.go           # Summary report generation
├── test/
│   └── dockerfuzz/
│       ├── corpus.go           # Malformed PDF generator (18 categories)
│       ├── dockerfuzz_test.go   # Docker sandbox fuzz harness
│       └── verify.go           # Post-run verification checks
├── testdata/
│   └── test-simple.pdf         # Test fixture
├── doc/
│   └── pdf2txt.1               # Man page (troff format)
├── Dockerfile                  # Multi-stage hardened container
├── docker-compose.yml          # Compose convenience config
├── pdf2txt-sandbox             # Shell wrapper for docker run
├── Makefile                    # Build, test, bench targets
├── go.mod                      # Go module (zero external deps)
└── README.md                   # This document
```

## 18. Standards Conformance

| Standard | Applicability |
|----------|--------------|
| ISO 32000-1:2008 (PDF 1.7) | Input format — supported via poppler |
| ISO 32000-2:2020 (PDF 2.0) | Input format — supported via poppler |
| RFC 3629 (UTF-8) | Output text encoding |
| RFC 8259 (JSON) | `--json` report format |
| RFC 2119 / RFC 8174 (BCP 14) | Requirement level keywords in this document |
| CIS Docker Benchmark v1.6.0 | Container hardening configuration |
| IEEE 1003.1-2017 (POSIX) | Signal handling (SIGINT, SIGTERM), atomic rename |

## 19. License

MIT License. See LICENSE file.

## 20. References

- [ISO 32000-2:2020] ISO, "Document management — Portable document format — Part 2: PDF 2.0"
- [RFC 3629] Yergeau, F., "UTF-8, a transformation format of ISO 10646", STD 63, November 2003
- [RFC 8259] Bray, T., Ed., "The JavaScript Object Notation (JSON) Data Interchange Format", STD 90, December 2017
- [RFC 2119] Bradner, S., "Key words for use in RFCs to Indicate Requirement Levels", BCP 14, March 1997
- [RFC 8174] Leiba, B., "Ambiguity of Uppercase vs Lowercase in RFC 2119 Key Words", BCP 14, May 2017
- [CIS Docker Benchmark v1.6.0] Center for Internet Security, "CIS Docker Benchmark"
- [poppler] freedesktop.org, "Poppler — PDF rendering library", https://poppler.freedesktop.org/
- [tesseract] Google, "Tesseract Open Source OCR Engine", https://github.com/tesseract-ocr/tesseract
