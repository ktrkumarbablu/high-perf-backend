package repository

import (
	"context"
	"high-perf-backend/internal/models"
)

// Repository defines the interface for data operations
type Repository interface {
	// Request operations
	CreateRequest(ctx context.Context, req *models.Request) error
	GetRequestByID(ctx context.Context, id uint) (*models.Request, error)
	UpdateRequest(ctx context.Context, req *models.Request) error
	ListRequests(ctx context.Context, userID string, limit, offset int) ([]*models.Request, error)

	// Role operations
	CreateRole(ctx context.Context, role *models.Role) error
	GetRoleByID(ctx context.Context, id uint) (*models.Role, error)
	GetRoleByName(ctx context.Context, name string) (*models.Role, error)
	UpdateRole(ctx context.Context, role *models.Role) error
	DeleteRole(ctx context.Context, id uint) error
	ListRoles(ctx context.Context, limit, offset int) ([]*models.Role, error)
	SeedDefaultRoles(ctx context.Context) error

	// User operations
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, id uint) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id uint) error
	ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error)
	SeedDefaultUsers(ctx context.Context) error

	// Auth operations
	CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error
	GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
	RecallRefreshTokensByUser(ctx context.Context, userID uint) error
	CreateAuditLog(ctx context.Context, log *models.AuditLog) error
	ListAuditLogs(ctx context.Context, limit, offset int) ([]*models.AuditLog, error)

	// Health check
	Ping(ctx context.Context) error

	// Close connection
	Close() error
}

// ErrorLogger defines the interface for error logging operations
type ErrorLogger interface {
	LogError(ctx context.Context, errorLog *models.ErrorLog) error
	GetErrorLogs(ctx context.Context, limit, offset int) ([]*models.ErrorLog, error)
	Close() error
}
