package tasks

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/users"
	"gorm.io/gorm"
)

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
