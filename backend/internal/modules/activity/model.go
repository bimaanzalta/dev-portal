package activity

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/users"
)

type TicketActivity struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	TicketID  uint       `gorm:"index;not null" json:"ticket_id"`
	UserID    uint       `gorm:"index;not null" json:"user_id"`
	User      users.User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Action    string     `gorm:"size:50;not null" json:"action"`
	Field     *string    `gorm:"size:50" json:"field"`
	OldValue  *string    `gorm:"size:500" json:"old_value"`
	NewValue  *string    `gorm:"size:500" json:"new_value"`
	CreatedAt time.Time  `json:"created_at"`
}

// Activity action constants
const (
	ActionCreated          = "created"
	ActionAssigned         = "assigned"
	ActionAssigneeAdded    = "assignee_added"
	ActionAssigneeRemoved  = "assignee_removed"
	ActionStatusChanged    = "status_changed"
	ActionPriorityChanged  = "priority_changed"
	ActionDueDateChanged   = "due_date_changed"
	ActionCommentAdded     = "comment_added"
	ActionWorklogAdded     = "worklog_added"
	ActionAttachmentAdded  = "attachment_added"
	ActionResolved         = "resolved"
	ActionClosed           = "closed"
	ActionReopened         = "reopened"
)
