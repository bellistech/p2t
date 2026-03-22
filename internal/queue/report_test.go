package queue

import (
	"fmt"
	"testing"
	"time"
)

func TestGenerateReport_AllSuccess(t *testing.T) {
	results := []Result{
		{Status: StatusComplete, TotalPages: 10, OCRPages: 2, BytesExtracted: 1000},
		{Status: StatusComplete, TotalPages: 5, OCRPages: 0, BytesExtracted: 500},
	}
	r := GenerateReport(results, 5*time.Second)
	if r.TotalFiles != 2 {
		t.Errorf("total = %d, want 2", r.TotalFiles)
	}
	if r.Succeeded != 2 {
		t.Errorf("succeeded = %d, want 2", r.Succeeded)
	}
	if r.TotalPages != 15 {
		t.Errorf("pages = %d, want 15", r.TotalPages)
	}
	if r.OCRPages != 2 {
		t.Errorf("ocr pages = %d, want 2", r.OCRPages)
	}
	if r.TotalBytes != 1500 {
		t.Errorf("bytes = %d, want 1500", r.TotalBytes)
	}
}

func TestGenerateReport_Mixed(t *testing.T) {
	results := []Result{
		{Status: StatusComplete, TotalPages: 5, BytesExtracted: 100},
		{Status: StatusFailed, Error: fmt.Errorf("bad pdf"), Job: Job{InputPath: "/bad.pdf"}},
		{Status: StatusSkipped},
	}
	r := GenerateReport(results, time.Second)
	if r.Succeeded != 1 {
		t.Errorf("succeeded = %d, want 1", r.Succeeded)
	}
	if r.Failed != 1 {
		t.Errorf("failed = %d, want 1", r.Failed)
	}
	if r.Skipped != 1 {
		t.Errorf("skipped = %d, want 1", r.Skipped)
	}
	if len(r.Errors) != 1 {
		t.Errorf("errors = %d, want 1", len(r.Errors))
	}
}

func TestGenerateReport_Empty(t *testing.T) {
	r := GenerateReport(nil, time.Second)
	if r.TotalFiles != 0 {
		t.Errorf("total = %d, want 0", r.TotalFiles)
	}
}
