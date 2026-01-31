package workerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IBM/sarama"
)

type kafkaPool struct {
	cfg           *config.WorkerPoolConfig
	kafkaCfg      *config.KafkaConfig
	repo          repository.Repository
	errorLogger   repository.ErrorLogger
	producer      sarama.SyncProducer
	consumerGroup sarama.ConsumerGroup
	workers       int32
	minWorkers    int
	maxWorkers    int
	totalTasks    int64
	failedTasks   int64
	pendingTasks  int32
	wg            sync.WaitGroup
	stopChan      chan struct{}
	scaler        *AutoScaler
	mu            sync.RWMutex
}

// NewKafkaPool creates a new Kafka-based worker pool with auto-scaling
func NewKafkaPool(
	workerCfg *config.WorkerPoolConfig,
	kafkaCfg *config.KafkaConfig,
	repo repository.Repository,
	errorLogger repository.ErrorLogger,
) (WorkerPool, error) {
	// Create Kafka producer
	producerConfig := sarama.NewConfig()
	producerConfig.Producer.RequiredAcks = sarama.WaitForAll
	producerConfig.Producer.Retry.Max = 5
	producerConfig.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(kafkaCfg.Brokers, producerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	// Create Kafka consumer group
	consumerConfig := sarama.NewConfig()
	consumerConfig.Version = sarama.V2_6_0_0
	consumerConfig.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	consumerConfig.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumerGroup, err := sarama.NewConsumerGroup(kafkaCfg.Brokers, kafkaCfg.ConsumerGroup, consumerConfig)
	if err != nil {
		producer.Close()
		return nil, fmt.Errorf("failed to create Kafka consumer group: %w", err)
	}

	pool := &kafkaPool{
		cfg:           workerCfg,
		kafkaCfg:      kafkaCfg,
		repo:          repo,
		errorLogger:   errorLogger,
		producer:      producer,
		consumerGroup: consumerGroup,
		minWorkers:    workerCfg.MinWorkers,
		maxWorkers:    workerCfg.MaxWorkers,
		stopChan:      make(chan struct{}),
	}

	pool.scaler = NewAutoScaler(workerCfg, pool)
	return pool, nil
}

func (p *kafkaPool) Start(ctx context.Context) error {
	log.Printf("Starting Kafka-based worker pool with %d initial consumers", p.minWorkers)

	// Start consumer group
	go func() {
		for {
			select {
			case <-p.stopChan:
				return
			default:
				handler := &consumerGroupHandler{pool: p}
				if err := p.consumerGroup.Consume(ctx, []string{p.kafkaCfg.Topic}, handler); err != nil {
					log.Printf("Error from consumer: %v", err)
				}
			}
		}
	}()

	// Start auto-scaler
	go p.scaler.Start(ctx)

	return nil
}

func (p *kafkaPool) Submit(task *Task) error {
	// Serialize task
	taskData, err := json.Marshal(task.Request)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	// Send to Kafka
	msg := &sarama.ProducerMessage{
		Topic: p.kafkaCfg.Topic,
		Value: sarama.ByteEncoder(taskData),
		Headers: []sarama.RecordHeader{
			{
				Key:   []byte("user_id"),
				Value: []byte(task.Request.UserID),
			},
		},
	}

	_, _, err = p.producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	atomic.AddInt64(&p.totalTasks, 1)
	atomic.AddInt32(&p.pendingTasks, 1)
	return nil
}

func (p *kafkaPool) Stop(ctx context.Context) error {
	log.Println("Stopping Kafka-based worker pool...")

	// Stop the scaler
	p.scaler.Stop()

	// Stop accepting new tasks
	close(p.stopChan)

	// Close consumer group
	if err := p.consumerGroup.Close(); err != nil {
		log.Printf("Error closing consumer group: %v", err)
	}

	// Close producer
	if err := p.producer.Close(); err != nil {
		log.Printf("Error closing producer: %v", err)
	}

	// Wait for all workers to finish
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("All Kafka workers stopped gracefully")
	case <-ctx.Done():
		log.Println("Kafka worker pool shutdown timeout")
	}

	return nil
}

func (p *kafkaPool) GetMetrics() *Metrics {
	return &Metrics{
		ActiveWorkers: int(atomic.LoadInt32(&p.workers)),
		QueueSize:     int(atomic.LoadInt32(&p.pendingTasks)),
		QueueCapacity: 0, // Kafka doesn't have a fixed capacity
		TotalTasks:    atomic.LoadInt64(&p.totalTasks),
		FailedTasks:   atomic.LoadInt64(&p.failedTasks),
	}
}

func (p *kafkaPool) ScaleUp(count int) {
	// For Kafka, scaling is handled by adding more consumer instances
	// This is a simplified version - in production, you'd manage consumer instances
	atomic.AddInt32(&p.workers, int32(count))
	log.Printf("Kafka pool scaled up by %d (total: %d)", count, atomic.LoadInt32(&p.workers))
}

func (p *kafkaPool) ScaleDown(count int) {
	current := atomic.LoadInt32(&p.workers)
	if current > int32(p.minWorkers) {
		atomic.AddInt32(&p.workers, -int32(count))
		log.Printf("Kafka pool scaled down by %d (total: %d)", count, atomic.LoadInt32(&p.workers))
	}
}

func (p *kafkaPool) processMessage(ctx context.Context, message *sarama.ConsumerMessage, retryCount int) error {
	atomic.AddInt32(&p.workers, 1)
	defer atomic.AddInt32(&p.workers, -1)

	// Deserialize task
	var req models.Request
	if err := json.Unmarshal(message.Value, &req); err != nil {
		return fmt.Errorf("failed to unmarshal task: %w", err)
	}

	// Process task
	req.Status = "processing"
	if err := p.repo.UpdateRequest(ctx, &req); err != nil {
		log.Printf("Failed to update request status: %v", err)
	}

	// Simulate processing
	time.Sleep(100 * time.Millisecond)

	// Update result
	req.Status = "completed"
	req.Result = fmt.Sprintf("Processed data: %s", req.Data)

	if err := p.repo.UpdateRequest(ctx, &req); err != nil {
		atomic.AddInt64(&p.failedTasks, 1)

		// Check if we should retry or send to DLQ
		if retryCount < p.kafkaCfg.MaxRetries {
			return err // Will be retried by Kafka
		}

		// Send to dead letter queue
		p.sendToDeadLetterQueue(message, err)
		p.logError(ctx, &req, err)
		return nil // Don't retry anymore
	}

	atomic.AddInt32(&p.pendingTasks, -1)
	return nil
}

func (p *kafkaPool) sendToDeadLetterQueue(message *sarama.ConsumerMessage, err error) {
	// Convert headers
	var headers []sarama.RecordHeader
	for _, h := range message.Headers {
		headers = append(headers, *h)
	}
	headers = append(headers, sarama.RecordHeader{
		Key:   []byte("error"),
		Value: []byte(err.Error()),
	})

	dlqMsg := &sarama.ProducerMessage{
		Topic:   p.kafkaCfg.DeadLetterTopic,
		Value:   sarama.ByteEncoder(message.Value),
		Headers: headers,
	}

	if _, _, err := p.producer.SendMessage(dlqMsg); err != nil {
		log.Printf("Failed to send message to DLQ: %v", err)
	} else {
		log.Printf("Message sent to dead letter queue: %s", string(message.Value))
	}
}

func (p *kafkaPool) logError(ctx context.Context, req *models.Request, err error) {
	errorLog := &models.ErrorLog{
		ErrorType:  "kafka_worker_error",
		Message:    err.Error(),
		RequestID:  fmt.Sprintf("%d", req.ID),
		UserID:     req.UserID,
		StatusCode: 500,
	}

	if logErr := p.errorLogger.LogError(ctx, errorLog); logErr != nil {
		log.Printf("Failed to log error: %v", logErr)
	}
}

// consumerGroupHandler implements sarama.ConsumerGroupHandler
type consumerGroupHandler struct {
	pool *kafkaPool
}

func (h *consumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			ctx, cancel := context.WithTimeout(context.Background(), h.pool.cfg.WorkerTimeout)
			if err := h.pool.processMessage(ctx, message, 0); err != nil {
				log.Printf("Error processing message: %v", err)
			}
			cancel()

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}
