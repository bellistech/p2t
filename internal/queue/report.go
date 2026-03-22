package queue

import "time"

// GenerateReport creates a summary from a slice of Results.
func GenerateReport(results []Result, totalDuration time.Duration) Report {
	r := Report{
		TotalFiles: len(results),
		Duration:   totalDuration,
	}

	for _, res := range results {
		switch res.Status {
		case StatusComplete:
			r.Succeeded++
			r.TotalPages += res.TotalPages
			r.OCRPages += res.OCRPages
			r.TotalBytes += res.BytesExtracted
		case StatusFailed:
			r.Failed++
			if res.Error != nil {
				r.Errors = append(r.Errors, FileError{
					Path:    res.Job.InputPath,
					Message: res.Error.Error(),
				})
			}
		case StatusSkipped:
			r.Skipped++
		}
	}

	return r
}
