package database

import (
	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/modules/comments"
	"github.com/dev-portal/backend/internal/modules/discord"
	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/roles"
	"github.com/dev-portal/backend/internal/modules/tasks"
	"github.com/dev-portal/backend/internal/modules/tickets"
	"github.com/dev-portal/backend/internal/modules/users"
	"github.com/dev-portal/backend/internal/modules/worklogs"
	"github.com/dev-portal/backend/internal/pkg/logger"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	logger.Log.Info("running database migrations")

	if err := db.AutoMigrate(
		&roles.Role{},
		&users.User{},
		&projects.Project{},
		&projects.ProjectDeveloper{},
		&projects.ProjectClient{},
		&tickets.Ticket{},
		&tickets.TicketAssignee{},
		&comments.TicketComment{},
		&worklogs.TicketWorklog{},
		&tickets.TicketAttachment{},
		&activity.TicketActivity{},
		&discord.DiscordWebhook{},
		&discord.DiscordNotification{},
		&tasks.DeveloperTask{},
		&tasks.TaskAttachment{},
	); err != nil {
		return err
	}

	// Ensure guest-submission columns are nullable. AutoMigrate does not
	// reliably drop NOT NULL from existing columns, so we enforce it here.
	nullableCols := []string{
		"ALTER TABLE tickets MODIFY COLUMN created_by bigint unsigned NULL",
		"ALTER TABLE ticket_activities MODIFY COLUMN user_id bigint unsigned NULL",
		"ALTER TABLE ticket_attachments MODIFY COLUMN uploaded_by bigint unsigned NULL",
	}
	for _, sql := range nullableCols {
		if err := db.Exec(sql).Error; err != nil {
			return err
		}
	}

	return nil
}
