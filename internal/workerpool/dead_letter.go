package workerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"log"

	"github.com/IBM/sarama"
)

// DeadLetterQueueHandler handles messages from the dead letter queue
type DeadLetterQueueHandler struct {
	kafkaCfg    *config.KafkaConfig
	errorLogger repository.ErrorLogger
	consumer    sarama.Consumer
}

// NewDeadLetterQueueHandler creates a new DLQ handler
func NewDeadLetterQueueHandler(kafkaCfg *config.KafkaConfig, errorLogger repository.ErrorLogger) (*DeadLetterQueueHandler, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true

	consumer, err := sarama.NewConsumer(kafkaCfg.Brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create DLQ consumer: %w", err)
	}

	return &DeadLetterQueueHandler{
		kafkaCfg:    kafkaCfg,
		errorLogger: errorLogger,
		consumer:    consumer,
	}, nil
}

// Start begins consuming from the dead letter queue
func (h *DeadLetterQueueHandler) Start(ctx context.Context) error {
	partitionConsumer, err := h.consumer.ConsumePartition(h.kafkaCfg.DeadLetterTopic, 0, sarama.OffsetNewest)
	if err != nil {
		return fmt.Errorf("failed to start DLQ partition consumer: %w", err)
	}

	log.Printf("Dead letter queue handler started for topic: %s", h.kafkaCfg.DeadLetterTopic)

	go func() {
		defer partitionConsumer.Close()

		for {
			select {
			case msg := <-partitionConsumer.Messages():
				h.handleDeadLetter(ctx, msg)
			case err := <-partitionConsumer.Errors():
				log.Printf("DLQ consumer error: %v", err)
			case <-ctx.Done():
				log.Println("DLQ handler stopped")
				return
			}
		}
	}()

	return nil
}

// handleDeadLetter processes a message from the DLQ
func (h *DeadLetterQueueHandler) handleDeadLetter(ctx context.Context, msg *sarama.ConsumerMessage) {
	var req models.Request
	if err := json.Unmarshal(msg.Value, &req); err != nil {
		log.Printf("Failed to unmarshal DLQ message: %v", err)
		return
	}

	// Extract error from headers
	var errorMsg string
	for _, header := range msg.Headers {
		if string(header.Key) == "error" {
			errorMsg = string(header.Value)
			break
		}
	}

	// Log to error database
	errorLog := &models.ErrorLog{
		ErrorType:  "dead_letter_queue",
		Message:    fmt.Sprintf("Message failed after max retries: %s", errorMsg),
		RequestID:  fmt.Sprintf("%d", req.ID),
		UserID:     req.UserID,
		StatusCode: 500,
		Metadata:   string(msg.Value),
	}

	if err := h.errorLogger.LogError(ctx, errorLog); err != nil {
		log.Printf("Failed to log DLQ error: %v", err)
	}

	log.Printf("Dead letter processed - RequestID: %d, UserID: %s, Error: %s", req.ID, req.UserID, errorMsg)
}

// Close closes the DLQ handler
func (h *DeadLetterQueueHandler) Close() error {
	return h.consumer.Close()
}
