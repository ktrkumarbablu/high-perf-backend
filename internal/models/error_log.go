package models

import (
	"time"

	"gorm.io/gorm"
)

// ErrorLog represents an error/exception logged in the database
type ErrorLog struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	ErrorType  string         `gorm:"index;not null" json:"error_type"` // http_error, grpc_error, worker_error, db_error
	Message    string         `gorm:"type:text;not null" json:"message"`
	StackTrace string         `gorm:"type:text" json:"stack_trace"`
	RequestID  string         `gorm:"index" json:"request_id"`
	UserID     string         `gorm:"index" json:"user_id"`
	Endpoint   string         `json:"endpoint"`
	Method     string         `json:"method"`
	StatusCode int            `json:"status_code"`
	Metadata   string         `gorm:"type:jsonb" json:"metadata"` // Additional context as JSON
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName specifies the table name for ErrorLog model
func (ErrorLog) TableName() string {
	return "error_logs"
}
