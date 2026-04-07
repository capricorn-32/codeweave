package compiler

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Submission represents a code submission to be judged
type Submission struct {
	ID       string
	Language string // "cpp" or "python"
	Code     string
	Input    string
	Result   chan *ExecutionResult
}

// WorkerPool manages a pool of workers processing submissions
type WorkerPool struct {
	jobs               chan *Submission
	executor           *DockerExecutor
	workers            int
	logger             *slog.Logger
	wg                 sync.WaitGroup
	done               chan struct{}
	activeCount        atomic.Int64
	maxQueueLength     atomic.Int64
	recentLatencies    chan int64 // Sliding window of latencies in ms
	maxRecentLatencies int
}

// MetricsSnapshot represents current system metrics
type MetricsSnapshot struct {
	ActiveContainers int64
	QueueLength      int
	P95Latency       int64
	MaxQueueLength   int64
	WorkersAvailable int
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(numWorkers, queueSize int, executor *DockerExecutor) *WorkerPool {
	wp := &WorkerPool{
		jobs:               make(chan *Submission, queueSize),
		executor:           executor,
		workers:            numWorkers,
		logger:             slog.Default(),
		done:               make(chan struct{}),
		maxRecentLatencies: 100,
		recentLatencies:    make(chan int64, 100),
	}

	// Start workers
	wp.wg.Add(numWorkers)
	for i := 0; i < numWorkers; i++ {
		go wp.worker(i)
	}

	return wp
}

// Submit adds a submission to the queue
func (wp *WorkerPool) Submit(submission *Submission) error {
	select {
	case wp.jobs <- submission:
		queueLen := len(wp.jobs)
		wp.logger.Debug("Submission queued", slog.String("id", submission.ID), slog.Int("queue_length", queueLen))
		// Update max queue length
		for {
			old := wp.maxQueueLength.Load()
			if int64(queueLen) <= old || wp.maxQueueLength.CompareAndSwap(old, int64(queueLen)) {
				break
			}
		}
		return nil
	case <-wp.done:
		return ErrWorkerPoolClosed
	}
}

// worker processes submissions from the queue
func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()
	wp.logger.Debug("Worker started", slog.Int("worker_id", id))

	for {
		select {
		case <-wp.done:
			wp.logger.Debug("Worker stopping", slog.Int("worker_id", id))
			return
		case submission := <-wp.jobs:
			if submission == nil {
				return
			}
			wp.processSubmission(submission)
		}
	}
}

// processSubmission executes a submission
func (wp *WorkerPool) processSubmission(submission *Submission) {
	defer func() {
		if r := recover(); r != nil {
			wp.logger.Error("Worker panic", slog.Any("panic", r))
			submission.Result <- &ExecutionResult{
				Success:       false,
				Error:         "Internal server error",
				ExecutionTime: 0,
				Verdict:       "RE",
			}
		}
	}()

	wp.activeCount.Add(1)
	defer wp.activeCount.Add(-1)

	startTime := time.Now()

	var result *ExecutionResult
	ctx := context.Background()

	switch submission.Language {
	case "cpp":
		result = wp.executor.ExecuteCpp(ctx, submission.Code, submission.Input)
	case "python":
		result = wp.executor.ExecutePython(ctx, submission.Code, submission.Input)
	default:
		result = &ExecutionResult{
			Success:       false,
			Error:         "Unsupported language: " + submission.Language,
			ExecutionTime: 0,
			Verdict:       "RE",
		}
	}

	elapsed := time.Since(startTime).Milliseconds()

	// Track latency
	select {
	case wp.recentLatencies <- elapsed:
	default:
		// Drain one if full
		select {
		case <-wp.recentLatencies:
		default:
		}
		wp.recentLatencies <- elapsed
	}

	wp.logger.Info(
		"Submission processed",
		slog.String("id", submission.ID),
		slog.String("language", submission.Language),
		slog.String("verdict", result.Verdict),
		slog.Int64("execution_time_ms", result.ExecutionTime),
	)

	submission.Result <- result
}

// Shutdown gracefully shuts down the worker pool
func (wp *WorkerPool) Shutdown(ctx context.Context) error {
	close(wp.done)
	wp.logger.Info("Shutting down worker pool")

	// Wait for workers with timeout
	done := make(chan struct{})
	go func() {
		wp.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		wp.logger.Info("Worker pool shutdown complete")
		return nil
	case <-ctx.Done():
		return ErrShutdownTimeout
	}
}

// QueueLength returns current queue length
func (wp *WorkerPool) QueueLength() int {
	return len(wp.jobs)
}

// ActiveCount returns number of actively processing submissions
func (wp *WorkerPool) ActiveCount() int64 {
	return wp.activeCount.Load()
}

// GetMetrics returns current system metrics
func (wp *WorkerPool) GetMetrics() MetricsSnapshot {
	queueLen := wp.QueueLength()
	p95 := wp.calculateP95Latency()

	return MetricsSnapshot{
		ActiveContainers: wp.activeCount.Load(),
		QueueLength:      queueLen,
		P95Latency:       p95,
		MaxQueueLength:   wp.maxQueueLength.Load(),
		WorkersAvailable: wp.workers,
	}
}

// calculateP95Latency calculates 95th percentile of recent latencies
func (wp *WorkerPool) calculateP95Latency() int64 {
	latencies := make([]int64, 0, wp.maxRecentLatencies)

drainLoop:
	for {
		select {
		case lat := <-wp.recentLatencies:
			latencies = append(latencies, lat)
		default:
			break drainLoop
		}
	}

	if len(latencies) == 0 {
		return 0
	}

	// Simple percentile calculation (not production-grade, but good enough)
	idx := (len(latencies) * 95) / 100
	if idx >= len(latencies) {
		idx = len(latencies) - 1
	}

	// Refill the channel
	for _, lat := range latencies {
		select {
		case wp.recentLatencies <- lat:
		default:
		}
	}

	return latencies[idx]
}

// Custom errors
var (
	ErrWorkerPoolClosed = InvalidOperationError("worker pool is closed")
	ErrShutdownTimeout  = InvalidOperationError("shutdown timeout exceeded")
)

// InvalidOperationError represents an invalid operation
type InvalidOperationError string

func (e InvalidOperationError) Error() string {
	return string(e)
}
