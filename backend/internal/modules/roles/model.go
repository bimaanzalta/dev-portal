package roles

import "time"

type Role struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	Slug      string    `gorm:"size:50;uniqueIndex;not null" json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Role slug constants
const (
	SlugSuperAdmin     = "super_admin"
	SlugLeadDeveloper  = "lead_developer"
	SlugProjectManager = "project_manager"
	SlugReporter       = "reporter"
	SlugClient         = "client"
	SlugDeveloper      = "developer"
)
