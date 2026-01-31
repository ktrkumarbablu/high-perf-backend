package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents the core user model
type User struct {
	ID                  uint           `gorm:"primarykey" json:"user_id"`
	Email               string         `gorm:"size:255;unique;not null" json:"email"`
	RoleID              uint           `gorm:"not null" json:"role_id"`
	Role                Role           `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Password            string         `gorm:"size:255;null" json:"-"` // Nullable for SSO users, never return in JSON
	IsActive            bool           `gorm:"default:true" json:"is_active"`
	IsLocked            bool           `gorm:"default:false" json:"is_locked"`
	LockReason          string         `gorm:"size:255;null" json:"lock_reason,omitempty"`
	FailedLoginAttempts int            `gorm:"default:0" json:"-"`
	LockExpiresAt       *time.Time     `json:"lock_expires_at,omitempty"`
	SSOEnabled          bool           `gorm:"default:false" json:"sso_enabled"`
	SSOProvider         string         `gorm:"size:50;null" json:"sso_provider,omitempty"`
	LastLoginAt         *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	UserDetails     *UserDetails             `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user_details,omitempty"`
	SecurityQA      []SecurityQuestionAnswer `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"security_qa,omitempty"`
	AccountRecovery []AccountRecovery        `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

// UserDetails represents additional user information
type UserDetails struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `gorm:"unique;not null" json:"user_id"`
	FirstName string    `gorm:"size:100;not null" json:"first_name"`
	LastName  string    `gorm:"size:100;not null" json:"last_name"`
	Phone     string    `gorm:"size:20" json:"phone,omitempty"`
	Address   string    `gorm:"type:text" json:"address,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SecurityQuestionAnswer stores security questions for account recovery
type SecurityQuestionAnswer struct {
	ID               uint      `gorm:"primarykey" json:"id"`
	UserID           uint      `gorm:"not null" json:"user_id"`
	SecurityQuestion string    `gorm:"size:255;not null" json:"security_question"`
	SecurityAnswer   string    `gorm:"size:255;not null" json:"-"` // Store hashed value, never return
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// AccountRecovery stores tokens for password reset and account unlock
type AccountRecovery struct {
	ID            uint       `gorm:"primarykey" json:"id"`
	UserID        uint       `gorm:"not null" json:"user_id"`
	RecoveryToken string     `gorm:"size:255;unique;not null" json:"recovery_token"`
	RecoveryType  string     `gorm:"size:50;not null" json:"recovery_type"` // password_reset, account_unlock
	ExpiresAt     time.Time  `gorm:"not null" json:"expires_at"`
	UsedAt        *time.Time `json:"used_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// UserDTO for creating/updating users
type UserDTO struct {
	Email       string `json:"email" binding:"required,email"`
	RoleID      uint   `json:"role_id" binding:"required"`
	Password    string `json:"password,omitempty"` // Optional for updates or SSO
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	Phone       string `json:"phone,omitempty"`
	Address     string `json:"address,omitempty"`
	IsActive    *bool  `json:"is_active,omitempty"`
	SSOEnabled  *bool  `json:"sso_enabled,omitempty"`
	SSOProvider string `json:"sso_provider,omitempty"`
}

func (User) TableName() string {
	return "users"
}

func (UserDetails) TableName() string {
	return "user_details"
}

func (SecurityQuestionAnswer) TableName() string {
	return "security_question_answers"
}

func (AccountRecovery) TableName() string {
	return "account_recoveries"
}
