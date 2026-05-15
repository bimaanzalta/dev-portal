package tickets

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/users"
	"gorm.io/gorm"
)

type Ticket struct {
	ID                uint             `gorm:"primaryKey" json:"id"`
	TicketNumber      string           `gorm:"size:20;uniqueIndex;not null" json:"ticket_number"`
	ProjectID         uint             `gorm:"index;not null" json:"project_id"`
	Project           projects.Project `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	Title             string           `gorm:"size:500;not null" json:"title"`
	Description       *string          `gorm:"type:text" json:"description"`
	Type              string           `gorm:"size:30;not null;index" json:"type"`
	Status            string           `gorm:"size:20;not null;default:new;index" json:"status"`
	Priority          string           `gorm:"size:20;not null;default:medium;index" json:"priority"`
	Source            string           `gorm:"size:20;not null;default:internal;index" json:"source"`
	CreatedBy         uint             `gorm:"index" json:"created_by"`
	Creator           users.User       `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	ReporterID        *uint            `gorm:"index" json:"reporter_id"`
	Reporter          *users.User      `gorm:"foreignKey:ReporterID" json:"reporter,omitempty"`
	ClientID          *uint            `gorm:"index" json:"client_id"`
	Client            *users.User      `gorm:"foreignKey:ClientID" json:"client,omitempty"`
	PrimaryAssigneeID *uint            `gorm:"index" json:"primary_assignee_id"`
	PrimaryAssignee   *users.User      `gorm:"foreignKey:PrimaryAssigneeID" json:"primary_assignee,omitempty"`
	DueDate           *time.Time       `json:"due_date"`
	EstimatedHours    *float64         `json:"estimated_hours"`
	AssignedAt        *time.Time       `json:"assigned_at"`
	StartedAt         *time.Time       `json:"started_at"`
	ResolvedAt        *time.Time       `json:"resolved_at"`
	ClosedAt          *time.Time       `json:"closed_at"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
	DeletedAt         gorm.DeletedAt   `gorm:"index" json:"-"`
	Assignees         []TicketAssignee `gorm:"foreignKey:TicketID" json:"assignees,omitempty"`

	// Public submission guest info — only set when source=public
	GuestName                *string `gorm:"size:255" json:"-"`
	GuestEmail               *string `gorm:"size:255" json:"-"`
	GuestPhone               *string `gorm:"size:50" json:"-"`
	PublicSubmissionIP       *string `gorm:"size:45" json:"-"`
	PublicSubmissionUserAgent *string `gorm:"size:500" json:"-"`
}

type TicketAssignee struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	TicketID    uint           `gorm:"index;not null" json:"ticket_id"`
	DeveloperID uint           `gorm:"index;not null" json:"developer_id"`
	Developer   users.User     `gorm:"foreignKey:DeveloperID" json:"developer,omitempty"`
	AssignedBy  uint           `json:"assigned_by"`
	AssignedAt  time.Time      `json:"assigned_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type TicketAttachment struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TicketID     uint           `gorm:"index;not null" json:"ticket_id"`
	UploadedBy   uint           `json:"uploaded_by"`
	Uploader     users.User     `gorm:"foreignKey:UploadedBy" json:"uploader,omitempty"`
	OriginalName string         `gorm:"size:255;not null" json:"original_name"`
	FileName     string         `gorm:"size:255;not null" json:"file_name"` // stored name on disk
	FilePath     string         `gorm:"size:500;not null" json:"-"`         // never exposed to frontend
	StorageDisk  string         `gorm:"size:50;not null;default:local" json:"storage_disk"`
	FileExt      string         `gorm:"size:20" json:"file_ext"`
	MimeType     string         `gorm:"size:100" json:"mime_type"`
	FileSize     int64          `json:"file_size"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// Ticket type constants
const (
	TypeBug            = "bug"
	TypeError          = "error"
	TypeFeatureRequest = "feature_request"
	TypeMaintenance    = "maintenance"
	TypeImprovement    = "improvement"
	TypeSupport        = "support"
	TypeTask           = "task"
	TypeDeployment     = "deployment"
	TypeDocumentation  = "documentation"
)

// Ticket status constants
const (
	StatusNew          = "new"
	StatusAssigned     = "assigned"
	StatusInProgress   = "in_progress"
	StatusNeedReview   = "need_review"
	StatusNeedFeedback = "need_feedback"
	StatusResolved     = "resolved"
	StatusClosed       = "closed"
	StatusBlocked      = "blocked"
	StatusReopened     = "reopened"
)

// Ticket priority constants
const (
	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)
