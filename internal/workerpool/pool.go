package workerpool

import (
	"context"
	"high-perf-backend/internal/models"
)

// Task represents a unit of work to be processed
type Task struct {
	Request *models.Request
	Context context.Context
}

// WorkerPool defines the interface for worker pool implementations
type WorkerPool interface {
	// Start initializes and starts the worker pool
	Start(ctx context.Context) error

	// Submit submits a task to the worker pool
	Submit(task *Task) error

	// Stop gracefully stops the worker pool
	Stop(ctx context.Context) error

	// GetMetrics returns current pool metrics
	GetMetrics() *Metrics
}

// Metrics represents worker pool metrics
type Metrics struct {
	ActiveWorkers int
	QueueSize     int
	QueueCapacity int
	TotalTasks    int64
	FailedTasks   int64
}
