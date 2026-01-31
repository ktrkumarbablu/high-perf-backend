package models

import (
	"time"
)

// RefreshToken represents a JWT refresh token
type RefreshToken struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	Token     string    `gorm:"size:255;unique;not null" json:"-"` // Store hashed token
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Revoked   bool      `gorm:"default:false" json:"revoked"`
	UserAgent string    `gorm:"size:255" json:"user_agent"`
	IPAddress string    `gorm:"size:45" json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuditLogType defines the type of audit event
type AuditLogType string

const (
	AuditLogin       AuditLogType = "LOGIN"
	AuditLogout      AuditLogType = "LOGOUT"
	AuditFailedLogin AuditLogType = "FAILED_LOGIN"
	AuditLockout     AuditLogType = "ACCOUNT_LOCKED"
)

// AuditLog tracks authentication events
type AuditLog struct {
	ID        uint         `gorm:"primarykey" json:"id"`
	UserID    uint         `gorm:"index" json:"user_id"` // Can be 0 if user not found/unknown
	Action    AuditLogType `gorm:"size:50;not null" json:"action"`
	IPAddress string       `gorm:"size:45" json:"ip_address"`
	UserAgent string       `gorm:"size:255" json:"user_agent"`
	Details   string       `gorm:"type:text" json:"details,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

// TokenResponse is returned on successful login/refresh
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds
	TokenType    string `json:"token_type"`
}

// LoginRequest for sign-in
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
