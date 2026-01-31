package repository

import (
	"context"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type errorLogger struct {
	db *gorm.DB
}

// NewErrorLogger creates a new error logger instance connected to the error database
func NewErrorLogger(cfg *config.DatabaseConfig) (ErrorLogger, error) {
	dsn := cfg.GetErrorDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to error database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get error database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(2)

	// Auto-migrate the error log schema
	if err := db.AutoMigrate(&models.ErrorLog{}); err != nil {
		return nil, fmt.Errorf("failed to migrate error database: %w", err)
	}

	return &errorLogger{db: db}, nil
}

func (e *errorLogger) LogError(ctx context.Context, errorLog *models.ErrorLog) error {
	return e.db.WithContext(ctx).Create(errorLog).Error
}

func (e *errorLogger) GetErrorLogs(ctx context.Context, limit, offset int) ([]*models.ErrorLog, error) {
	var logs []*models.ErrorLog
	err := e.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}

func (e *errorLogger) Close() error {
	sqlDB, err := e.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
