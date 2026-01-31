package service

import (
	"context"
	"fmt"
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"high-perf-backend/internal/workerpool"
	"log"
)

// BusinessService handles the core business logic
type BusinessService struct {
	repo        repository.Repository
	errorLogger repository.ErrorLogger
	workerPool  workerpool.WorkerPool
}

// NewBusinessService creates a new business service instance
func NewBusinessService(
	repo repository.Repository,
	errorLogger repository.ErrorLogger,
	workerPool workerpool.WorkerPool,
) *BusinessService {
	return &BusinessService{
		repo:        repo,
		errorLogger: errorLogger,
		workerPool:  workerPool,
	}
}

// ProcessRequest handles incoming requests by submitting them to the worker pool
func (s *BusinessService) ProcessRequest(ctx context.Context, userID, data string) (*models.Request, error) {
	// Create request record
	req := &models.Request{
		UserID: userID,
		Data:   data,
		Status: "pending",
	}

	// Save to database
	if err := s.repo.CreateRequest(ctx, req); err != nil {
		s.logError(ctx, "db_error", "Failed to create request", err, userID, "")
		return nil, fmt.Errorf("unable to process your request")
	}

	// Submit to worker pool
	task := &workerpool.Task{
		Request: req,
		Context: ctx,
	}

	if err := s.workerPool.Submit(task); err != nil {
		// Update request status to failed
		req.Status = "failed"
		req.Result = "Failed to submit to worker pool"
		s.repo.UpdateRequest(ctx, req)

		s.logError(ctx, "worker_error", "Failed to submit task to worker pool", err, userID, fmt.Sprintf("%d", req.ID))
		return nil, fmt.Errorf("unable to process your request")
	}

	log.Printf("Request %d submitted to worker pool for user %s", req.ID, userID)
	return req, nil
}

// GetRequestStatus retrieves the status of a request
func (s *BusinessService) GetRequestStatus(ctx context.Context, requestID uint) (*models.Request, error) {
	req, err := s.repo.GetRequestByID(ctx, requestID)
	if err != nil {
		s.logError(ctx, "db_error", "Failed to get request", err, "", fmt.Sprintf("%d", requestID))
		return nil, fmt.Errorf("unable to process your request")
	}
	return req, nil
}

// GetWorkerPoolMetrics returns current worker pool metrics
func (s *BusinessService) GetWorkerPoolMetrics() *workerpool.Metrics {
	return s.workerPool.GetMetrics()
}

// logError logs an error to the error database
func (s *BusinessService) logError(ctx context.Context, errorType, message string, err error, userID, requestID string) {
	errorLog := &models.ErrorLog{
		ErrorType: errorType,
		Message:   message,
		UserID:    userID,
		RequestID: requestID,
	}

	if err != nil {
		errorLog.StackTrace = err.Error()
	}

	if logErr := s.errorLogger.LogError(ctx, errorLog); logErr != nil {
		log.Printf("Failed to log error: %v", logErr)
	}
}
