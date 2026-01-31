package service

import (
	"context"
	"fmt"
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"high-perf-backend/internal/workerpool"
	"log"

	"golang.org/x/crypto/bcrypt"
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

// Role Service Methods

// CreateRole creates a new role
func (s *BusinessService) CreateRole(ctx context.Context, dto models.RoleDTO) (*models.Role, error) {
	role := &models.Role{
		Name:        dto.Name,
		Description: dto.Description,
	}
	if dto.IsActive != nil {
		role.IsActive = *dto.IsActive
	} else {
		role.IsActive = true // Default to true
	}

	if err := s.repo.CreateRole(ctx, role); err != nil {
		s.logError(ctx, "db_error", "Failed to create role", err, "", "")
		return nil, err
	}
	return role, nil
}

// GetRole retrieves a role by ID
func (s *BusinessService) GetRole(ctx context.Context, id uint) (*models.Role, error) {
	role, err := s.repo.GetRoleByID(ctx, id)
	if err != nil {
		// Don't log "record not found" as system error, usually
		return nil, err
	}
	return role, nil
}

// ListRoles retrieves a paginated list of roles
func (s *BusinessService) ListRoles(ctx context.Context, limit, offset int) ([]*models.Role, error) {
	roles, err := s.repo.ListRoles(ctx, limit, offset)
	if err != nil {
		s.logError(ctx, "db_error", "Failed to list roles", err, "", "")
		return nil, err
	}
	return roles, nil
}

// UpdateRole updates an existing role
func (s *BusinessService) UpdateRole(ctx context.Context, id uint, dto models.RoleDTO) (*models.Role, error) {
	role, err := s.repo.GetRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	role.Name = dto.Name
	role.Description = dto.Description
	if dto.IsActive != nil {
		role.IsActive = *dto.IsActive
	}

	if err := s.repo.UpdateRole(ctx, role); err != nil {
		s.logError(ctx, "db_error", "Failed to update role", err, "", fmt.Sprintf("%d", id))
		return nil, err
	}
	return role, nil
}

// DeleteRole deletes a role
func (s *BusinessService) DeleteRole(ctx context.Context, id uint) error {
	if err := s.repo.DeleteRole(ctx, id); err != nil {
		s.logError(ctx, "db_error", "Failed to delete role", err, "", fmt.Sprintf("%d", id))
		return err
	}
	return nil
}

// User Service Methods

// CreateUser creates a new user with hashed password
func (s *BusinessService) CreateUser(ctx context.Context, dto models.UserDTO) (*models.User, error) {
	// Hash password
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Email:      dto.Email,
		RoleID:     dto.RoleID,
		Password:   string(hashedPwd),
		IsActive:   true, // Default
		SSOEnabled: false,
		UserDetails: &models.UserDetails{
			FirstName: dto.FirstName,
			LastName:  dto.LastName,
			Phone:     dto.Phone,
			Address:   dto.Address,
		},
	}

	if dto.IsActive != nil {
		user.IsActive = *dto.IsActive
	}
	if dto.SSOEnabled != nil {
		user.SSOEnabled = *dto.SSOEnabled
	}
	if dto.SSOProvider != "" {
		user.SSOProvider = dto.SSOProvider
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		s.logError(ctx, "db_error", "Failed to create user", err, "", "")
		return nil, err
	}
	return user, nil
}

// GetUser retrieves a user by ID
func (s *BusinessService) GetUser(ctx context.Context, id uint) (*models.User, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// ListUsers retrieves a paginated list of users
func (s *BusinessService) ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error) {
	users, err := s.repo.ListUsers(ctx, limit, offset)
	if err != nil {
		s.logError(ctx, "db_error", "Failed to list users", err, "", "")
		return nil, err
	}
	return users, nil
}

// UpdateUser updates an existing user
func (s *BusinessService) UpdateUser(ctx context.Context, id uint, dto models.UserDTO) (*models.User, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields
	user.Email = dto.Email
	user.RoleID = dto.RoleID

	if dto.Password != "" {
		hashedPwd, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		user.Password = string(hashedPwd)
	}

	if dto.IsActive != nil {
		user.IsActive = *dto.IsActive
	}
	if dto.SSOEnabled != nil {
		user.SSOEnabled = *dto.SSOEnabled
	}
	if dto.SSOProvider != "" {
		user.SSOProvider = dto.SSOProvider
	}

	// Update UserDetails
	if user.UserDetails == nil {
		user.UserDetails = &models.UserDetails{}
	}
	user.UserDetails.FirstName = dto.FirstName
	user.UserDetails.LastName = dto.LastName
	user.UserDetails.Phone = dto.Phone
	user.UserDetails.Address = dto.Address

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		s.logError(ctx, "db_error", "Failed to update user", err, "", fmt.Sprintf("%d", id))
		return nil, err
	}
	return user, nil
}

// DeleteUser deletes a user
func (s *BusinessService) DeleteUser(ctx context.Context, id uint) error {
	if err := s.repo.DeleteUser(ctx, id); err != nil {
		s.logError(ctx, "db_error", "Failed to delete user", err, "", fmt.Sprintf("%d", id))
		return err
	}
	return nil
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
