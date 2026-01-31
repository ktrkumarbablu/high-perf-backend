package handler

import (
	"context"
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"high-perf-backend/internal/service"
	pb "high-perf-backend/pkg/proto"
	"log"
)

// GRPCHandler implements the gRPC service
type GRPCHandler struct {
	pb.UnimplementedProcessServiceServer
	service     *service.BusinessService
	errorLogger repository.ErrorLogger
}

// NewGRPCHandler creates a new gRPC handler
func NewGRPCHandler(service *service.BusinessService, errorLogger repository.ErrorLogger) *GRPCHandler {
	return &GRPCHandler{
		service:     service,
		errorLogger: errorLogger,
	}
}

// ProcessRequest handles gRPC ProcessRequest calls
func (h *GRPCHandler) ProcessRequest(ctx context.Context, req *pb.ProcessRequestReq) (*pb.ProcessRequestRes, error) {
	result, err := h.service.ProcessRequest(ctx, req.UserId, req.Data)
	if err != nil {
		h.logGRPCError(ctx, "grpc_error", "Failed to process request", err, req.UserId, "")
		return &pb.ProcessRequestRes{
			Success: false,
			Message: "unable to process your request",
		}, nil
	}

	return &pb.ProcessRequestRes{
		Success:   true,
		Message:   "Request submitted successfully",
		RequestId: uint32(result.ID),
	}, nil
}

// GetRequestStatus handles gRPC GetRequestStatus calls
func (h *GRPCHandler) GetRequestStatus(ctx context.Context, req *pb.GetRequestStatusReq) (*pb.GetRequestStatusRes, error) {
	result, err := h.service.GetRequestStatus(ctx, uint(req.RequestId))
	if err != nil {
		h.logGRPCError(ctx, "grpc_error", "Failed to get request status", err, "", string(rune(req.RequestId)))
		return &pb.GetRequestStatusRes{
			Success: false,
			Message: "unable to process your request",
		}, nil
	}

	return &pb.GetRequestStatusRes{
		Success: true,
		Status:  result.Status,
		Result:  result.Result,
		Message: "Request status retrieved successfully",
	}, nil
}

// HealthCheck handles gRPC HealthCheck calls
func (h *GRPCHandler) HealthCheck(ctx context.Context, req *pb.HealthCheckReq) (*pb.HealthCheckRes, error) {
	return &pb.HealthCheckRes{
		Healthy: true,
		Message: "Service is healthy",
	}, nil
}

// logGRPCError logs gRPC errors to the error database
func (h *GRPCHandler) logGRPCError(ctx context.Context, errorType, message string, err error, userID, requestID string) {
	errorLog := &models.ErrorLog{
		ErrorType:  errorType,
		Message:    message,
		UserID:     userID,
		RequestID:  requestID,
		StatusCode: 500,
	}

	if err != nil {
		errorLog.StackTrace = err.Error()
	}

	if logErr := h.errorLogger.LogError(ctx, errorLog); logErr != nil {
		log.Printf("Failed to log gRPC error: %v", logErr)
	}
}
