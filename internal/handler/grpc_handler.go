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

// User Management Handlers

func (h *GRPCHandler) CreateUser(ctx context.Context, req *pb.CreateUserReq) (*pb.CreateUserRes, error) {
	dto := models.UserDTO{
		Email:       req.Email,
		RoleID:      uint(req.RoleId),
		Password:    req.Password,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Phone:       req.Phone,
		Address:     req.Address,
		IsActive:    &req.IsActive,
		SSOEnabled:  &req.SsoEnabled,
		SSOProvider: req.SsoProvider,
	}

	user, err := h.service.CreateUser(ctx, dto)
	if err != nil {
		h.logGRPCError(ctx, "grpc_error", "Failed to create user", err, "", "")
		return &pb.CreateUserRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.CreateUserRes{
		Success: true,
		Message: "User created successfully",
		User:    convertToProtoUser(user),
	}, nil
}

func (h *GRPCHandler) GetUser(ctx context.Context, req *pb.GetUserReq) (*pb.GetUserRes, error) {
	user, err := h.service.GetUser(ctx, uint(req.UserId))
	if err != nil {
		return &pb.GetUserRes{
			Success: false,
			Message: "User not found",
		}, nil
	}

	return &pb.GetUserRes{
		Success: true,
		Message: "User retrieved successfully",
		User:    convertToProtoUser(user),
	}, nil
}

func (h *GRPCHandler) ListUsers(ctx context.Context, req *pb.ListUsersReq) (*pb.ListUsersRes, error) {
	users, err := h.service.ListUsers(ctx, int(req.Limit), int(req.Offset))
	if err != nil {
		h.logGRPCError(ctx, "grpc_error", "Failed to list users", err, "", "")
		return &pb.ListUsersRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	var protoUsers []*pb.User
	for _, u := range users {
		protoUsers = append(protoUsers, convertToProtoUser(u))
	}

	return &pb.ListUsersRes{
		Success: true,
		Message: "Users retrieved successfully",
		Users:   protoUsers,
	}, nil
}

func (h *GRPCHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserReq) (*pb.UpdateUserRes, error) {
	dto := models.UserDTO{
		Email:       req.Email,
		RoleID:      uint(req.RoleId),
		Password:    req.Password,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Phone:       req.Phone,
		Address:     req.Address,
		IsActive:    &req.IsActive,
		SSOEnabled:  &req.SsoEnabled,
		SSOProvider: req.SsoProvider,
	}

	user, err := h.service.UpdateUser(ctx, uint(req.UserId), dto)
	if err != nil {
		h.logGRPCError(ctx, "grpc_error", "Failed to update user", err, "", "")
		return &pb.UpdateUserRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.UpdateUserRes{
		Success: true,
		Message: "User updated successfully",
		User:    convertToProtoUser(user),
	}, nil
}

func (h *GRPCHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserReq) (*pb.DeleteUserRes, error) {
	if err := h.service.DeleteUser(ctx, uint(req.UserId)); err != nil {
		h.logGRPCError(ctx, "grpc_error", "Failed to delete user", err, "", "")
		return &pb.DeleteUserRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.DeleteUserRes{
		Success: true,
		Message: "User deleted successfully",
	}, nil
}

func convertToProtoUser(u *models.User) *pb.User {
	protoUser := &pb.User{
		UserId:     uint32(u.ID),
		Email:      u.Email,
		RoleId:     uint32(u.RoleID),
		IsActive:   u.IsActive,
		IsLocked:   u.IsLocked,
		SsoEnabled: u.SSOEnabled,
		CreatedAt:  u.CreatedAt.String(),
	}

	if u.UserDetails != nil {
		protoUser.FirstName = u.UserDetails.FirstName
		protoUser.LastName = u.UserDetails.LastName
		protoUser.Phone = u.UserDetails.Phone
		protoUser.Address = u.UserDetails.Address
	}

	return protoUser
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
