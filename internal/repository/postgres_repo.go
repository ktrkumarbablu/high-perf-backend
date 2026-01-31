package repository

import (
	"context"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/models"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository creates a new PostgreSQL repository instance
func NewPostgresRepository(cfg *config.DatabaseConfig) (Repository, error) {
	dsn := cfg.GetAppDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Auto-migrate the schema
	if err := db.AutoMigrate(&models.Request{}, &models.Role{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &postgresRepository{db: db}, nil
}

func (r *postgresRepository) CreateRequest(ctx context.Context, req *models.Request) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *postgresRepository) GetRequestByID(ctx context.Context, id uint) (*models.Request, error) {
	var req models.Request
	err := r.db.WithContext(ctx).First(&req, id).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *postgresRepository) UpdateRequest(ctx context.Context, req *models.Request) error {
	return r.db.WithContext(ctx).Save(req).Error
}

func (r *postgresRepository) ListRequests(ctx context.Context, userID string, limit, offset int) ([]*models.Request, error) {
	var requests []*models.Request
	query := r.db.WithContext(ctx)

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&requests).Error
	return requests, err
}

// Role Operations

func (r *postgresRepository) CreateRole(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *postgresRepository) GetRoleByID(ctx context.Context, id uint) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *postgresRepository) GetRoleByName(ctx context.Context, name string) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *postgresRepository) UpdateRole(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *postgresRepository) DeleteRole(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Role{}, id).Error
}

func (r *postgresRepository) ListRoles(ctx context.Context, limit, offset int) ([]*models.Role, error) {
	var roles []*models.Role
	err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Order("id ASC").Find(&roles).Error
	return roles, err
}

func (r *postgresRepository) SeedDefaultRoles(ctx context.Context) error {
	adminRoleName := "Admin"
	_, err := r.GetRoleByName(ctx, adminRoleName)
	if err == nil {
		// Role already exists, skip
		return nil
	}

	// Create default Admin role
	adminRole := &models.Role{
		Name:        adminRoleName,
		Description: "Default Administrator Role",
		IsActive:    true,
	}

	return r.CreateRole(ctx, adminRole)
}

func (r *postgresRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return sqlDB.PingContext(ctx)
}

func (r *postgresRepository) Close() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
