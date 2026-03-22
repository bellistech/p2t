package queue

import "time"

// Status represents the processing state of a job.
type Status int

const (
	StatusPending Status = iota
	StatusProcessing
	StatusComplete
	StatusFailed
	StatusSkipped
)

func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusProcessing:
		return "processing"
	case StatusComplete:
		return "complete"
	case StatusFailed:
		return "failed"
	case StatusSkipped:
		return "skipped"
	default:
		return "unknown"
	}
}

// Job represents a single PDF-to-text conversion task.
type Job struct {
	InputPath  string
	OutputPath string
	MaxSize    int64
}

// Result holds the outcome of processing a single Job.
type Result struct {
	Job            Job
	Status         Status
	BytesExtracted int
	TotalPages     int
	OCRPages       int
	EmptyPages     []int
	Duration       time.Duration
	Error          error
}

// Report summarizes the outcome of processing all jobs.
type Report struct {
	TotalFiles int           `json:"total_files"`
	Succeeded  int           `json:"succeeded"`
	Failed     int           `json:"failed"`
	Skipped    int           `json:"skipped"`
	TotalPages int           `json:"total_pages"`
	OCRPages   int           `json:"ocr_pages"`
	TotalBytes int           `json:"total_bytes"`
	Duration   time.Duration `json:"duration"`
	Errors     []FileError   `json:"errors,omitempty"`
}

// FileError records a per-file error for structured reporting.
type FileError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// ProgressFunc is called after each job completes.
type ProgressFunc func(completed, total int, current string)
