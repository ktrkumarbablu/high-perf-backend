package workerpool

import (
	"context"
	"high-perf-backend/internal/config"
	"log"
	"time"
)

// AutoScaler handles automatic scaling of worker pools
type AutoScaler struct {
	cfg      *config.WorkerPoolConfig
	pool     interface{} // Can be memoryPool or kafkaPool
	stopChan chan struct{}
}

// NewAutoScaler creates a new auto-scaler
func NewAutoScaler(cfg *config.WorkerPoolConfig, pool interface{}) *AutoScaler {
	return &AutoScaler{
		cfg:      cfg,
		pool:     pool,
		stopChan: make(chan struct{}),
	}
}

// Start begins the auto-scaling loop
func (s *AutoScaler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.cfg.ScaleInterval)
	defer ticker.Stop()

	log.Printf("Auto-scaler started (interval: %v)", s.cfg.ScaleInterval)

	for {
		select {
		case <-ticker.C:
			s.evaluate()
		case <-s.stopChan:
			log.Println("Auto-scaler stopped")
			return
		case <-ctx.Done():
			log.Println("Auto-scaler context cancelled")
			return
		}
	}
}

// Stop stops the auto-scaler
func (s *AutoScaler) Stop() {
	close(s.stopChan)
}

// evaluate checks current load and scales accordingly
func (s *AutoScaler) evaluate() {
	switch p := s.pool.(type) {
	case *memoryPool:
		s.evaluateMemoryPool(p)
	case *kafkaPool:
		s.evaluateKafkaPool(p)
	}
}

func (s *AutoScaler) evaluateMemoryPool(pool *memoryPool) {
	metrics := pool.GetMetrics()

	if metrics.QueueCapacity == 0 {
		return
	}

	// Calculate queue utilization
	utilization := float64(metrics.QueueSize) / float64(metrics.QueueCapacity)

	log.Printf("Memory pool metrics - Workers: %d, Queue: %d/%d (%.2f%%), Total: %d, Failed: %d",
		metrics.ActiveWorkers, metrics.QueueSize, metrics.QueueCapacity, utilization*100,
		metrics.TotalTasks, metrics.FailedTasks)

	// Scale up if queue is filling up
	if utilization >= s.cfg.ScaleUpThreshold && metrics.ActiveWorkers < s.cfg.MaxWorkers {
		scaleCount := s.calculateScaleUpCount(metrics.ActiveWorkers)
		log.Printf("High load detected (%.2f%%), scaling up by %d workers", utilization*100, scaleCount)
		pool.ScaleUp(scaleCount)
	}

	// Scale down if queue is mostly empty
	if utilization <= s.cfg.ScaleDownThreshold && metrics.ActiveWorkers > s.cfg.MinWorkers {
		scaleCount := s.calculateScaleDownCount(metrics.ActiveWorkers)
		log.Printf("Low load detected (%.2f%%), scaling down by %d workers", utilization*100, scaleCount)
		pool.ScaleDown(scaleCount)
	}
}

func (s *AutoScaler) evaluateKafkaPool(pool *kafkaPool) {
	metrics := pool.GetMetrics()

	// For Kafka, we use queue size as a proxy for consumer lag
	log.Printf("Kafka pool metrics - Workers: %d, Pending: %d, Total: %d, Failed: %d",
		metrics.ActiveWorkers, metrics.QueueSize, metrics.TotalTasks, metrics.FailedTasks)

	// Simple scaling based on pending messages
	if metrics.QueueSize > 100 && metrics.ActiveWorkers < s.cfg.MaxWorkers {
		scaleCount := s.calculateScaleUpCount(metrics.ActiveWorkers)
		log.Printf("High Kafka lag detected (%d messages), scaling up by %d workers", metrics.QueueSize, scaleCount)
		pool.ScaleUp(scaleCount)
	}

	if metrics.QueueSize < 10 && metrics.ActiveWorkers > s.cfg.MinWorkers {
		scaleCount := s.calculateScaleDownCount(metrics.ActiveWorkers)
		log.Printf("Low Kafka lag detected (%d messages), scaling down by %d workers", metrics.QueueSize, scaleCount)
		pool.ScaleDown(scaleCount)
	}
}

func (s *AutoScaler) calculateScaleUpCount(currentWorkers int) int {
	// Scale up by 25% or at least 1 worker
	scaleCount := currentWorkers / 4
	if scaleCount < 1 {
		scaleCount = 1
	}

	// Don't exceed max workers
	if currentWorkers+scaleCount > s.cfg.MaxWorkers {
		scaleCount = s.cfg.MaxWorkers - currentWorkers
	}

	return scaleCount
}

func (s *AutoScaler) calculateScaleDownCount(currentWorkers int) int {
	// Scale down by 25% or at least 1 worker
	scaleCount := currentWorkers / 4
	if scaleCount < 1 {
		scaleCount = 1
	}

	// Don't go below min workers
	if currentWorkers-scaleCount < s.cfg.MinWorkers {
		scaleCount = currentWorkers - s.cfg.MinWorkers
	}

	return scaleCount
}
