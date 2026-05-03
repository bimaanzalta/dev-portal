package projects

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/users"
)

type Project struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Name        string     `gorm:"size:255;not null" json:"name"`
	Slug        string     `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Description *string    `gorm:"type:text" json:"description"`
	ClientName  *string    `gorm:"size:255" json:"client_name"`
	Status      string     `gorm:"size:20;not null;default:develop;index" json:"status"`
	Priority    string     `gorm:"size:20;not null;default:medium" json:"priority"`
	StartDate   *time.Time `json:"start_date"`
	Deadline    *time.Time `json:"deadline"`
	CreatedBy   uint       `json:"created_by"`
	Creator     users.User `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ProjectDeveloper struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	ProjectID     uint       `gorm:"index;not null" json:"project_id"`
	Project       Project    `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	DeveloperID   uint       `gorm:"index;not null" json:"developer_id"`
	Developer     users.User `gorm:"foreignKey:DeveloperID" json:"developer,omitempty"`
	RoleInProject string     `gorm:"size:50;default:developer" json:"role_in_project"`
	JoinedAt      time.Time  `json:"joined_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Project status constants
const (
	StatusDevelop   = "develop"
	StatusMaintain  = "maintain"
	StatusOnHold    = "on_hold"
	StatusCompleted = "completed"
	StatusArchived  = "archived"
)
