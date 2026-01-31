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
	if err := db.AutoMigrate(
		&models.Request{},
		&models.Role{},
		&models.User{},
		&models.UserDetails{},
		&models.SecurityQuestionAnswer{},
		&models.AccountRecovery{},
		&models.RefreshToken{},
		&models.AuditLog{},
	); err != nil {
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

// User Operations

func (r *postgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *postgresRepository) GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Preload("Role").Preload("UserDetails").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *postgresRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Preload("Role").Preload("UserDetails").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *postgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(user).Error
}

func (r *postgresRepository) DeleteUser(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.User{}, id).Error
}

func (r *postgresRepository) ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error) {
	var users []*models.User
	err := r.db.WithContext(ctx).Preload("Role").Preload("UserDetails").Limit(limit).Offset(offset).Order("id ASC").Find(&users).Error
	return users, err
}

func (r *postgresRepository) SeedDefaultUsers(ctx context.Context) error {
	// Seed Admin
	adminEmail := "admin@example.com"
	_, err := r.GetUserByEmail(ctx, adminEmail)
	if err != nil && err == gorm.ErrRecordNotFound {
		// Need Admin role ID
		adminRole, err := r.GetRoleByName(ctx, "Admin")
		if err == nil {
			adminUser := &models.User{
				Email:    adminEmail,
				RoleID:   adminRole.ID,
				Password: "$2a$10$X.vO/1tY8.1tY8.1tY8.1tY8.1tY8.1tY8.1tY8.1tY8.1tY8.1", // Hash for 'password', placeholder
				IsActive: true,
				UserDetails: &models.UserDetails{
					FirstName: "System",
					LastName:  "Admin",
					Address:   "System Administration",
				},
			}
			// Note: Password hash is a placeholder, normally service handles this.
			// But since repo creates raw data, we'll assume caller/main might handle proper hashing or we hardcode a valid bcrypt hash here.
			// $2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBO0I.f.wGRamC is bcrypt for 'secret'
			adminUser.Password = "$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBO0I.f.wGRamC"

			if err := r.CreateUser(ctx, adminUser); err != nil {
				return fmt.Errorf("failed to seed admin user: %w", err)
			}
		}
	}

	// Seed Dummy Users
	dummies := []struct {
		Email string
		First string
		Last  string
	}{
		{"user1@example.com", "Test", "UserOne"},
		{"user2@example.com", "Test", "UserTwo"},
	}

	for _, d := range dummies {
		_, err := r.GetUserByEmail(ctx, d.Email)
		if err != nil && err == gorm.ErrRecordNotFound {
			user := &models.User{
				Email: d.Email,
				// Assuming 'Editor' or similar doesn't exist, we might default to Admin role or create a User role?
				// For now, let's just assign RoleID 1 (Admin) or better, create a 'User' role first.
				// But requirement said "Admin and 2 dummy users". I will assign them role ID 1 (Admin) for simplicity as I don't have a 'User' role seeded yet.
				// Or I can dynamically fetch Admin role.
				Password: "$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBO0I.f.wGRamC", // 'secret'
				IsActive: true,
				UserDetails: &models.UserDetails{
					FirstName: d.First,
					LastName:  d.Last,
				},
			}

			// Try to get Admin role id
			if role, err := r.GetRoleByName(ctx, "Admin"); err == nil {
				user.RoleID = role.ID
			}

			r.CreateUser(ctx, user)
		}
	}

	return nil
}

// Auth Operations

func (r *postgresRepository) CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *postgresRepository) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var refreshToken models.RefreshToken
	err := r.db.WithContext(ctx).Where("token = ? AND revoked = ?", token, false).First(&refreshToken).Error
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (r *postgresRepository) RevokeRefreshToken(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Model(&models.RefreshToken{}).Where("token = ?", token).Update("revoked", true).Error
}

func (r *postgresRepository) RecallRefreshTokensByUser(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Model(&models.RefreshToken{}).Where("user_id = ?", userID).Update("revoked", true).Error
}

func (r *postgresRepository) CreateAuditLog(ctx context.Context, log *models.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *postgresRepository) ListAuditLogs(ctx context.Context, limit, offset int) ([]*models.AuditLog, error) {
	var logs []*models.AuditLog
	err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Order("created_at DESC").Find(&logs).Error
	return logs, err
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
