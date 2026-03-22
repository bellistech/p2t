package pdfutil

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"sync"
)

// ExtractionResult holds the combined result of a parallel PDF extraction.
type ExtractionResult struct {
	Text       []byte
	TotalPages int
	OCRPages   int
	EmptyPages []int
	Errors     []string
}

type pageResult struct {
	PageNum int
	Text    []byte
	WasOCR  bool
	Err     error
}

// ExtractPDFParallel extracts text from all pages using N workers.
// Pages are extracted in parallel but assembled in order.
func ExtractPDFParallel(ctx context.Context, path string, workers int) (*ExtractionResult, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if path == "" {
		return nil, ErrEmptyPath
	}
	if workers < 1 {
		return nil, fmt.Errorf("workers must be >= 1, got %d", workers)
	}

	totalPages, err := GetPageCount(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get page count: %w", err)
	}

	if totalPages == 0 {
		return &ExtractionResult{TotalPages: 0}, nil
	}

	pageCh := make(chan int, totalPages)
	for i := 1; i <= totalPages; i++ {
		pageCh <- i
	}
	close(pageCh)

	resultCh := make(chan pageResult, totalPages)

	var wg sync.WaitGroup
	for w := 0; w < workers && w < totalPages; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for pageNum := range pageCh {
				select {
				case <-ctx.Done():
					resultCh <- pageResult{PageNum: pageNum, Err: ctx.Err()}
					return
				default:
				}

				text, err := ExtractPageText(ctx, path, pageNum)
				wasOCR := false

				// OCR fallback: if text extraction yields empty/whitespace
				if err == nil && isEffectivelyEmpty(text) {
					ocrText, ocrErr := OCRPage(ctx, path, pageNum)
					if ocrErr == nil && len(ocrText) > 0 {
						text = ocrText
						wasOCR = true
					}
				}

				resultCh <- pageResult{
					PageNum: pageNum,
					Text:    text,
					WasOCR:  wasOCR,
					Err:     err,
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	results := make([]pageResult, 0, totalPages)
	for r := range resultCh {
		results = append(results, r)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].PageNum < results[j].PageNum
	})

	var combined bytes.Buffer
	combined.Grow(totalPages * 2048)

	result := &ExtractionResult{
		TotalPages: totalPages,
	}

	for _, r := range results {
		if r.Err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("page %d: %v", r.PageNum, r.Err))
			continue
		}
		if r.WasOCR {
			result.OCRPages++
		}
		if isEffectivelyEmpty(r.Text) {
			result.EmptyPages = append(result.EmptyPages, r.PageNum)
		}
		combined.Write(r.Text)
		if len(r.Text) > 0 && r.Text[len(r.Text)-1] != '\n' {
			combined.WriteByte('\n')
		}
	}

	result.Text = combined.Bytes()
	return result, nil
}

func isEffectivelyEmpty(text []byte) bool {
	for _, b := range text {
		if b != ' ' && b != '\n' && b != '\r' && b != '\t' && b != '\f' {
			return false
		}
	}
	return true
}
