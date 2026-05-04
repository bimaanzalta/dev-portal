package worklogs

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/users"
	"gorm.io/gorm"
)

type TicketWorklog struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	TicketID        uint           `gorm:"index;not null" json:"ticket_id"`
	DeveloperID     uint           `gorm:"index;not null" json:"developer_id"`
	Developer       users.User     `gorm:"foreignKey:DeveloperID" json:"developer,omitempty"`
	DurationMinutes int            `gorm:"not null" json:"duration_minutes"`
	WorkDate        time.Time      `gorm:"type:date;not null" json:"work_date"`
	Description     *string        `gorm:"type:text" json:"description"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
