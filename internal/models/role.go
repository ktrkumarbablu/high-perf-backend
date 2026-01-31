package models

import (
	"time"

	"gorm.io/gorm"
)

// Role represents a user role
type Role struct {
	ID          uint           `gorm:"primarykey" json:"role_id"`
	Name        string         `gorm:"size:255;not null;unique" json:"role_name"`
	Description string         `gorm:"type:text" json:"role_description"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_date"`
	UpdatedAt   time.Time      `json:"updated_time"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// RoleDTO represents payload for creating/updating a role
type RoleDTO struct {
	Name        string `json:"role_name" binding:"required"`
	Description string `json:"role_description"`
	IsActive    *bool  `json:"is_active"`
}

func (Role) TableName() string {
	return "roles"
}
