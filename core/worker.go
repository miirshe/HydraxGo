package core

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/credential-brute-forcer/types"
	"github.com/credential-brute-forcer/utils"
)

// WorkerPool manages a pool of workers for concurrent task processing
type WorkerPool struct {
	workers     []*Worker
	taskQueue   chan types.Task
	resultsChan chan *types.AuthResult
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	logger      *utils.Logger
}

// Worker represents a single worker that processes authentication tasks
type Worker struct {
	id          int
	taskQueue   chan types.Task
	resultsChan chan *types.AuthResult
	protocols   map[string]types.Protocol
	logger      *utils.Logger
	timeout     time.Duration
	retryCount  int
	retryDelay  time.Duration
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workerCount int, taskQueueSize int, protocols map[string]types.Protocol, logger *utils.Logger, timeout time.Duration, retryCount int, retryDelay time.Duration) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	taskQueue := make(chan types.Task, taskQueueSize)
	resultsChan := make(chan *types.AuthResult, workerCount*2) // Buffer for results

	pool := &WorkerPool{
		taskQueue:   taskQueue,
		resultsChan: resultsChan,
		ctx:         ctx,
		cancel:      cancel,
		logger:      logger,
	}

	// Create workers
	for i := 0; i < workerCount; i++ {
		worker := &Worker{
			id:          i + 1,
			taskQueue:   taskQueue,
			resultsChan: resultsChan,
			protocols:   protocols,
			logger:      logger,
			timeout:     timeout,
			retryCount:  retryCount,
			retryDelay:  retryDelay,
		}
		pool.workers = append(pool.workers, worker)
	}

	return pool
}

// Start starts all workers in the pool
func (wp *WorkerPool) Start() {
	wp.logger.Info("Starting worker pool with %d workers", len(wp.workers))

	for _, worker := range wp.workers {
		wp.wg.Add(1)
		go worker.run(wp.ctx, &wp.wg)
	}
}

// Stop gracefully stops all workers
func (wp *WorkerPool) Stop() {
	wp.logger.Info("Stopping worker pool...")

	// Close task queue to signal no more tasks
	close(wp.taskQueue)

	// Cancel context to signal workers to stop
	wp.cancel()

	// Wait for all workers to finish
	wp.wg.Wait()

	// Close results channel
	close(wp.resultsChan)

	wp.logger.Info("Worker pool stopped")
}

// SubmitTask submits a task to the worker pool
func (wp *WorkerPool) SubmitTask(task types.Task) error {
	select {
	case wp.taskQueue <- task:
		return nil
	case <-wp.ctx.Done():
		return fmt.Errorf("worker pool is shutting down")
	default:
		return fmt.Errorf("task queue is full")
	}
}

// GetResultsChannel returns the channel for receiving results
func (wp *WorkerPool) GetResultsChannel() <-chan *types.AuthResult {
	return wp.resultsChan
}

// run is the main worker loop
func (w *Worker) run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	w.logger.Debug("Worker %d started", w.id)

	for {
		select {
		case task, ok := <-w.taskQueue:
			if !ok {
				// Task queue closed, worker should exit
				w.logger.Debug("Worker %d: task queue closed, exiting", w.id)
				return
			}

			// Process the task
			result := w.processTask(task)

			// Send result
			select {
			case w.resultsChan <- result:
			case <-ctx.Done():
				w.logger.Debug("Worker %d: context cancelled while sending result", w.id)
				return
			}

		case <-ctx.Done():
			w.logger.Debug("Worker %d: context cancelled, exiting", w.id)
			return
		}
	}
}

// processTask processes a single authentication task
func (w *Worker) processTask(task types.Task) *types.AuthResult {
	w.logger.Debug("Worker %d: processing task %s://%s with %s:%s",
		w.id, task.Protocol, task.Target, task.Username, task.Password)

	// Get the protocol implementation
	protocol, exists := w.protocols[task.Protocol]
	if !exists {
		return &types.AuthResult{
			Success:   false,
			Target:    task.Target,
			Protocol:  task.Protocol,
			Username:  task.Username,
			Password:  task.Password,
			Timestamp: time.Now(),
			Error:     fmt.Errorf("protocol %s not supported", task.Protocol),
		}
	}

	// Validate target format
	if err := protocol.ValidateTarget(task.Target); err != nil {
		return &types.AuthResult{
			Success:   false,
			Target:    task.Target,
			Protocol:  task.Protocol,
			Username:  task.Username,
			Password:  task.Password,
			Timestamp: time.Now(),
			Error:     fmt.Errorf("invalid target format: %w", err),
		}
	}

	// Attempt authentication with retry logic
	var lastErr error
	for attempt := 0; attempt <= w.retryCount; attempt++ {
		if attempt > 0 {
			// Wait before retry
			time.Sleep(w.retryDelay * time.Duration(attempt))
			w.logger.Debug("Worker %d: retry attempt %d for %s://%s",
				w.id, attempt, task.Protocol, task.Target)
		}

		// Create a timeout context for this attempt
		ctx, cancel := context.WithTimeout(context.Background(), w.timeout)

		// Perform authentication in a goroutine to respect timeout
		resultChan := make(chan *types.AuthResult, 1)
		go func() {
			result, err := protocol.Authenticate(task.Target, task.Username, task.Password)
			if err != nil {
				result = &types.AuthResult{
					Success:   false,
					Target:    task.Target,
					Protocol:  task.Protocol,
					Username:  task.Username,
					Password:  task.Password,
					Timestamp: time.Now(),
					Error:     err,
				}
			}
			resultChan <- result
		}()

		// Wait for result or timeout
		select {
		case result := <-resultChan:
			cancel()
			if result.Success || !w.isRetryableError(result.Error) {
				return result
			}
			lastErr = result.Error
		case <-ctx.Done():
			cancel()
			lastErr = fmt.Errorf("authentication timeout after %v", w.timeout)
		}
	}

	// All retries exhausted
	return &types.AuthResult{
		Success:   false,
		Target:    task.Target,
		Protocol:  task.Protocol,
		Username:  task.Username,
		Password:  task.Password,
		Timestamp: time.Now(),
		Error:     fmt.Errorf("max retries exceeded, last error: %w", lastErr),
	}
}

// isRetryableError determines if an error should trigger a retry
func (w *Worker) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()

	// Network-related errors that should be retried
	retryableErrors := []string{
		"connection refused",
		"connection reset",
		"timeout",
		"network unreachable",
		"host unreachable",
		"temporary failure",
		"i/o timeout",
	}

	for _, retryable := range retryableErrors {
		if contains(errStr, retryable) {
			return true
		}
	}

	return false
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
