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

	return db.AutoMigrate(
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
	)
}
