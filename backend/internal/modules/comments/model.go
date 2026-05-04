package comments

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/users"
	"gorm.io/gorm"
)

type TicketComment struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	TicketID   uint           `gorm:"index;not null" json:"ticket_id"`
	UserID     uint           `gorm:"index;not null" json:"user_id"`
	User       users.User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Comment    string         `gorm:"type:text;not null" json:"comment"`
	Visibility string         `gorm:"size:20;not null;default:public" json:"visibility"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

const (
	VisibilityPublic   = "public"
	VisibilityInternal = "internal"
)
