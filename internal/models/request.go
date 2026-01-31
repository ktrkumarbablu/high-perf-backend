package models

import (
	"time"

	"gorm.io/gorm"
)

// Request represents a user request stored in the database
type Request struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UserID    string         `gorm:"index;not null" json:"user_id"`
	Data      string         `gorm:"type:text" json:"data"`
	Status    string         `gorm:"index;default:'pending'" json:"status"` // pending, processing, completed, failed
	Result    string         `gorm:"type:text" json:"result"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// RequestDTO is the data transfer object for API requests
type RequestDTO struct {
	UserID string `json:"user_id" binding:"required"`
	Data   string `json:"data" binding:"required"`
}

// TableName specifies the table name for Request model
func (Request) TableName() string {
	return "requests"
}
