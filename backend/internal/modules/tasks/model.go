package tasks

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/users"
	"gorm.io/gorm"
)

type TaskAttachment struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TaskID       uint           `gorm:"index;not null" json:"task_id"`
	UploadedBy   uint           `gorm:"index;not null" json:"uploaded_by"`
	Uploader     users.User     `gorm:"foreignKey:UploadedBy" json:"uploader,omitempty"`
	OriginalName string         `gorm:"size:255;not null" json:"original_name"`
	FileName     string         `gorm:"size:255;not null" json:"file_name"`
	FilePath     string         `gorm:"size:500;not null" json:"-"`
	StorageDisk  string         `gorm:"size:50;not null;default:local" json:"storage_disk"`
	FileExt      string         `gorm:"size:20" json:"file_ext"`
	MimeType     string         `gorm:"size:100" json:"mime_type"`
	FileSize     int64          `json:"file_size"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type DeveloperTask struct {
	ID               uint              `gorm:"primaryKey" json:"id"`
	Title            string            `gorm:"size:500;not null" json:"title"`
	Description      *string           `gorm:"type:text" json:"description"`
	Priority         string            `gorm:"size:10;not null;default:p2;index" json:"priority"`
	Status           string            `gorm:"size:20;not null;default:todo;index" json:"status"`
	ProjectID        *uint             `gorm:"index" json:"project_id"`
	Project          *projects.Project `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	OwnerID          *uint             `gorm:"index" json:"owner_id"`
	Owner            *users.User       `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedBy        uint              `gorm:"index;not null" json:"created_by"`
	Creator          users.User        `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	StartDate        *time.Time        `json:"start_date"`
	EndDate          *time.Time        `json:"end_date"`
	CompletedDate    *time.Time        `json:"completed_date"`
	Notes            *string           `gorm:"type:text" json:"notes"`
	DiscordThreadURL *string           `gorm:"size:500" json:"discord_thread_url"`
	Source           *string           `gorm:"size:100" json:"source"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	DeletedAt        gorm.DeletedAt    `gorm:"index" json:"-"`
}
