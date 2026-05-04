package users

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/roles"
	"gorm.io/gorm"
)

type User struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:255;not null" json:"name"`
	Username        *string        `gorm:"size:100;uniqueIndex" json:"username"`
	Email           string         `gorm:"size:255;uniqueIndex" json:"email"`
	PasswordHash    *string        `gorm:"size:255" json:"-"`
	AvatarURL       *string        `gorm:"size:500" json:"avatar_url"`
	RoleID          *uint          `gorm:"index" json:"role_id"`
	Role            *roles.Role    `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Status          string         `gorm:"size:20;not null;default:pending_approval;index" json:"status"`
	GitHubID        *int64         `gorm:"uniqueIndex" json:"github_id"`
	GitHubUsername  *string        `gorm:"size:255" json:"github_username"`
	GitHubEmail     *string        `gorm:"size:255" json:"github_email"`
	GitHubAvatarURL *string        `gorm:"size:500" json:"github_avatar_url"`
	DiscordUserID   *string        `gorm:"size:100" json:"discord_user_id"`
	DiscordUsername *string        `gorm:"size:100" json:"discord_username"`
	ApprovedBy      *uint          `json:"approved_by"`
	ApprovedAt      *time.Time     `json:"approved_at"`
	RejectedBy      *uint          `json:"rejected_by"`
	RejectedAt      *time.Time     `json:"rejected_at"`
	SuspendedAt     *time.Time     `json:"suspended_at"`
	LastLoginAt     *time.Time     `json:"last_login_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// User status constants
const (
	StatusPendingApproval = "pending_approval"
	StatusActive          = "active"
	StatusRejected        = "rejected"
	StatusSuspended       = "suspended"
)
