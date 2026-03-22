package queue

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// WorkerPool manages concurrent file processing.
type WorkerPool struct {
	workers     int
	pageWorkers int
	jobs        chan Job
	results     chan Result
	onProgress  ProgressFunc
	total       int
	completed   atomic.Int32
}

// NewWorkerPool creates a new worker pool with the given concurrency.
func NewWorkerPool(workers, pageWorkers int) (*WorkerPool, error) {
	if workers < 1 {
		return nil, fmt.Errorf("workers must be >= 1, got %d", workers)
	}
	if pageWorkers < 1 {
		pageWorkers = 1
	}
	return &WorkerPool{
		workers:     workers,
		pageWorkers: pageWorkers,
		jobs:        make(chan Job, 1000),
		results:     make(chan Result, 1000),
	}, nil
}

// SetProgressFunc sets a callback invoked after each job completes.
func (p *WorkerPool) SetProgressFunc(fn ProgressFunc) {
	p.onProgress = fn
}

// Submit adds a job to the queue.
func (p *WorkerPool) Submit(job Job) {
	p.total++
	p.jobs <- job
}

// Start launches worker goroutines and begins processing.
// Returns immediately. Use Results() to read outcomes.
func (p *WorkerPool) Start(ctx context.Context) {
	close(p.jobs) // no more submissions after start

	var wg sync.WaitGroup
	for i := 0; i < p.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range p.jobs {
				select {
				case <-ctx.Done():
					p.results <- Result{
						Job:    job,
						Status: StatusSkipped,
						Error:  ctx.Err(),
					}
					continue
				default:
				}

				result := ProcessFile(ctx, job, p.pageWorkers)
				p.results <- result

				n := int(p.completed.Add(1))
				if p.onProgress != nil {
					p.onProgress(n, p.total, job.InputPath)
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(p.results)
	}()
}

// Results returns the channel to read results from.
func (p *WorkerPool) Results() <-chan Result {
	return p.results
}
