package projects

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/users"
	"gorm.io/gorm"
)

type Project struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	Slug        string         `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Description *string        `gorm:"type:text" json:"description"`
	ClientName  *string        `gorm:"size:255" json:"client_name"`
	Status      string         `gorm:"size:20;not null;default:develop;index" json:"status"`
	Priority    string         `gorm:"size:20;not null;default:medium" json:"priority"`
	StartDate   *time.Time     `json:"start_date"`
	Deadline    *time.Time     `json:"deadline"`
	CreatedBy   uint           `json:"created_by"`
	Creator     users.User     `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Public ticket submission
	PublicTicketEnabled        bool    `gorm:"default:false" json:"public_ticket_enabled"`
	PublicTicketToken          *string `gorm:"size:64;uniqueIndex" json:"public_ticket_token,omitempty"`
	PublicTicketTitle          *string `gorm:"size:255" json:"public_ticket_title"`
	PublicTicketDescription    *string `gorm:"type:text" json:"public_ticket_description"`
	PublicTicketSuccessMessage *string `gorm:"type:text" json:"public_ticket_success_message"`
}

type ProjectDeveloper struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	ProjectID     uint           `gorm:"index;not null" json:"project_id"`
	Project       Project        `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	DeveloperID   uint           `gorm:"index;not null" json:"developer_id"`
	Developer     users.User     `gorm:"foreignKey:DeveloperID" json:"developer,omitempty"`
	RoleInProject string         `gorm:"size:50;default:developer" json:"role_in_project"`
	JoinedAt      time.Time      `json:"joined_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// ProjectClient links a client user to projects they are allowed to submit tickets for.
type ProjectClient struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ProjectID uint           `gorm:"index;not null" json:"project_id"`
	Project   Project        `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	ClientID  uint           `gorm:"index;not null" json:"client_id"`
	Client    users.User     `gorm:"foreignKey:ClientID" json:"client,omitempty"`
	CreatedBy uint           `json:"created_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Project status constants
const (
	StatusDevelop   = "develop"
	StatusMaintain  = "maintain"
	StatusOnHold    = "on_hold"
	StatusCompleted = "completed"
	StatusArchived  = "archived"
)
