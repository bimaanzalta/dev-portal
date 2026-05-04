package discord

import (
	"time"

	"gorm.io/gorm"
)

type DiscordWebhook struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	ProjectID   *uint          `gorm:"index" json:"project_id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	WebhookURL  string         `gorm:"size:500;not null" json:"webhook_url"`
	ChannelName *string        `gorm:"size:255" json:"channel_name"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type DiscordNotification struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	TicketID     *uint      `gorm:"index" json:"ticket_id"`
	ProjectID    *uint      `gorm:"index" json:"project_id"`
	EventType    string     `gorm:"size:50;not null" json:"event_type"`
	WebhookID    *uint      `json:"webhook_id"`
	Message      string     `gorm:"type:text;not null" json:"message"`
	Status       string     `gorm:"size:20;not null" json:"status"`
	ErrorMessage *string    `gorm:"type:text" json:"error_message"`
	SentAt       *time.Time `json:"sent_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Discord event types
const (
	EventTicketCreated  = "ticket_created"
	EventTicketAssigned = "ticket_assigned"
)

// Notification statuses
const (
	NotificationPending = "pending"
	NotificationSent    = "sent"
	NotificationFailed  = "failed"
)
