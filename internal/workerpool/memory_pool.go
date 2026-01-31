package workerpool

import (
	"context"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

type memoryPool struct {
	cfg         *config.WorkerPoolConfig
	repo        repository.Repository
	errorLogger repository.ErrorLogger
	taskQueue   chan *Task
	workers     int32
	minWorkers  int
	maxWorkers  int
	totalTasks  int64
	failedTasks int64
	wg          sync.WaitGroup
	stopChan    chan struct{}
	scaler      *AutoScaler
	mu          sync.RWMutex
}

// NewMemoryPool creates a new memory-based worker pool with auto-scaling
func NewMemoryPool(cfg *config.WorkerPoolConfig, repo repository.Repository, errorLogger repository.ErrorLogger) WorkerPool {
	pool := &memoryPool{
		cfg:         cfg,
		repo:        repo,
		errorLogger: errorLogger,
		taskQueue:   make(chan *Task, cfg.QueueSize),
		minWorkers:  cfg.MinWorkers,
		maxWorkers:  cfg.MaxWorkers,
		stopChan:    make(chan struct{}),
	}

	pool.scaler = NewAutoScaler(cfg, pool)
	return pool
}

func (p *memoryPool) Start(ctx context.Context) error {
	log.Printf("Starting memory-based worker pool with %d initial workers", p.minWorkers)

	// Start minimum number of workers
	for i := 0; i < p.minWorkers; i++ {
		p.startWorker()
	}

	// Start auto-scaler
	go p.scaler.Start(ctx)

	return nil
}

func (p *memoryPool) Submit(task *Task) error {
	select {
	case p.taskQueue <- task:
		atomic.AddInt64(&p.totalTasks, 1)
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("task queue is full, timeout submitting task")
	}
}

func (p *memoryPool) Stop(ctx context.Context) error {
	log.Println("Stopping memory-based worker pool...")

	// Stop accepting new tasks
	close(p.stopChan)

	// Stop the scaler
	p.scaler.Stop()

	// Close task queue
	close(p.taskQueue)

	// Wait for all workers to finish with timeout
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("All workers stopped gracefully")
	case <-ctx.Done():
		log.Println("Worker pool shutdown timeout, some tasks may be incomplete")
	}

	return nil
}

func (p *memoryPool) GetMetrics() *Metrics {
	return &Metrics{
		ActiveWorkers: int(atomic.LoadInt32(&p.workers)),
		QueueSize:     len(p.taskQueue),
		QueueCapacity: cap(p.taskQueue),
		TotalTasks:    atomic.LoadInt64(&p.totalTasks),
		FailedTasks:   atomic.LoadInt64(&p.failedTasks),
	}
}

func (p *memoryPool) startWorker() {
	atomic.AddInt32(&p.workers, 1)
	p.wg.Add(1)

	go func() {
		defer func() {
			atomic.AddInt32(&p.workers, -1)
			p.wg.Done()
		}()

		for {
			select {
			case task, ok := <-p.taskQueue:
				if !ok {
					// Channel closed, exit worker
					return
				}
				p.processTask(task)
			case <-p.stopChan:
				return
			}
		}
	}()
}

func (p *memoryPool) stopWorker() {
	// Workers will naturally stop when queue is empty
	// This is handled by the scaler reducing workers gradually
}

func (p *memoryPool) processTask(task *Task) {
	ctx, cancel := context.WithTimeout(task.Context, p.cfg.WorkerTimeout)
	defer cancel()

	// Update request status to processing
	task.Request.Status = "processing"
	if err := p.repo.UpdateRequest(ctx, task.Request); err != nil {
		log.Printf("Failed to update request status: %v", err)
	}

	// Simulate processing (in real scenario, this would be business logic)
	// For now, we'll just mark it as completed
	time.Sleep(100 * time.Millisecond) // Simulate work

	// Update request with result
	task.Request.Status = "completed"
	task.Request.Result = fmt.Sprintf("Processed data: %s", task.Request.Data)

	if err := p.repo.UpdateRequest(ctx, task.Request); err != nil {
		log.Printf("Failed to update request result: %v", err)
		atomic.AddInt64(&p.failedTasks, 1)

		// Log error to error database
		p.logError(ctx, task.Request, err)
	}
}

func (p *memoryPool) logError(ctx context.Context, req *models.Request, err error) {
	errorLog := &models.ErrorLog{
		ErrorType:  "worker_error",
		Message:    err.Error(),
		RequestID:  fmt.Sprintf("%d", req.ID),
		UserID:     req.UserID,
		StatusCode: 500,
	}

	if logErr := p.errorLogger.LogError(ctx, errorLog); logErr != nil {
		log.Printf("Failed to log error: %v", logErr)
	}
}

// ScaleUp adds more workers to the pool
func (p *memoryPool) ScaleUp(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	currentWorkers := int(atomic.LoadInt32(&p.workers))
	if currentWorkers >= p.maxWorkers {
		return
	}

	toAdd := count
	if currentWorkers+toAdd > p.maxWorkers {
		toAdd = p.maxWorkers - currentWorkers
	}

	for i := 0; i < toAdd; i++ {
		p.startWorker()
	}

	log.Printf("Scaled up: added %d workers (total: %d)", toAdd, atomic.LoadInt32(&p.workers))
}

// ScaleDown removes workers from the pool
func (p *memoryPool) ScaleDown(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	currentWorkers := int(atomic.LoadInt32(&p.workers))
	if currentWorkers <= p.minWorkers {
		return
	}

	toRemove := count
	if currentWorkers-toRemove < p.minWorkers {
		toRemove = currentWorkers - p.minWorkers
	}

	// Workers will naturally exit when they finish current tasks
	// We signal them to stop by closing stopChan temporarily
	for i := 0; i < toRemove; i++ {
		select {
		case p.stopChan <- struct{}{}:
		default:
		}
	}

	log.Printf("Scaled down: removing %d workers (target: %d)", toRemove, currentWorkers-toRemove)
}
