package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/database"
	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/modules/comments"
	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/roles"
	"github.com/dev-portal/backend/internal/modules/tickets"
	"github.com/dev-portal/backend/internal/modules/users"
	"github.com/dev-portal/backend/internal/modules/worklogs"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/dev-portal/backend/internal/pkg/logger"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	if os.Getenv("APP_ENV") != "production" {
		godotenv.Load()
	}

	cfg := config.Load()
	logger.Init(cfg.App.Env)

	db, err := database.Connect(cfg.DB, cfg.App.Env)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate:", err)
	}

	seedRoles(db)
	seedUsers(db)
	seedProjects(db)
	seedTickets(db)

	fmt.Println("Seed completed successfully!")
}

func seedRoles(db *gorm.DB) {
	roleData := []roles.Role{
		{Name: "Super Admin", Slug: constants.RoleSuperAdmin},
		{Name: "Lead Developer", Slug: constants.RoleLeadDeveloper},
		{Name: "Project Manager", Slug: constants.RoleProjectManager},
		{Name: "Reporter", Slug: constants.RoleReporter},
		{Name: "Client", Slug: constants.RoleClient},
		{Name: "Developer", Slug: constants.RoleDeveloper},
	}

	for _, r := range roleData {
		var existing roles.Role
		if db.Where("slug = ?", r.Slug).First(&existing).Error != nil {
			db.Create(&r)
			fmt.Printf("Created role: %s\n", r.Name)
		}
	}
}

func hashPassword(password string) *string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}
	s := string(hash)
	return &s
}

func seedUsers(db *gorm.DB) {
	var superAdminRole, leadDevRole, pmRole, reporterRole, clientRole, devRole roles.Role
	db.Where("slug = ?", constants.RoleSuperAdmin).First(&superAdminRole)
	db.Where("slug = ?", constants.RoleLeadDeveloper).First(&leadDevRole)
	db.Where("slug = ?", constants.RoleProjectManager).First(&pmRole)
	db.Where("slug = ?", constants.RoleReporter).First(&reporterRole)
	db.Where("slug = ?", constants.RoleClient).First(&clientRole)
	db.Where("slug = ?", constants.RoleDeveloper).First(&devRole)

	clientUsername := "client"
	reporterUsername := "reporter"

	now := time.Now()
	userData := []users.User{
		{Name: "Admin User", Email: "admin@devportal.com", RoleID: &superAdminRole.ID, Status: constants.UserStatusActive, ApprovedAt: &now},
		{Name: "Lead Dev", Email: "lead@devportal.com", RoleID: &leadDevRole.ID, Status: constants.UserStatusActive, ApprovedAt: &now},
		{Name: "Project Manager", Email: "pm@devportal.com", RoleID: &pmRole.ID, Status: constants.UserStatusActive, ApprovedAt: &now},
		{Name: "Reporter User", Email: "reporter@example.com", Username: &reporterUsername, PasswordHash: hashPassword("password123"), RoleID: &reporterRole.ID, Status: constants.UserStatusActive, ApprovedAt: &now},
		{Name: "Client User", Email: "client@example.com", Username: &clientUsername, PasswordHash: hashPassword("password123"), RoleID: &clientRole.ID, Status: constants.UserStatusActive, ApprovedAt: &now},
		{Name: "Developer One", Email: "dev1@devportal.com", RoleID: &devRole.ID, Status: constants.UserStatusActive, ApprovedAt: &now},
	}

	for _, u := range userData {
		var existing users.User
		if db.Where("email = ?", u.Email).First(&existing).Error != nil {
			db.Create(&u)
			fmt.Printf("Created user: %s\n", u.Name)
		}
	}
}

func seedProjects(db *gorm.DB) {
	var admin users.User
	db.Where("email = ?", "admin@devportal.com").First(&admin)

	type projectSeed struct {
		project            projects.Project
		publicTitle        string
		publicDescription  string
		publicSuccessMsg   string
	}

	seeds := []projectSeed{
		{
			project:           projects.Project{Name: "Belanja Smart", Slug: "belanja-smart", Status: constants.ProjectStatusMaintain, Priority: constants.PriorityMedium, CreatedBy: admin.ID},
			publicTitle:       "Submit a ticket — Belanja Smart",
			publicDescription: "Report an issue or request a feature for the Belanja Smart platform.",
			publicSuccessMsg:  "Thank you! Your ticket has been submitted and our team will review it shortly.",
		},
		{
			project:           projects.Project{Name: "Qaraa Pages", Slug: "qaraa-pages", Status: constants.ProjectStatusDevelop, Priority: constants.PriorityHigh, CreatedBy: admin.ID},
			publicTitle:       "Submit a ticket — Qaraa Pages",
			publicDescription: "Report an issue or request a feature for Qaraa Pages.",
			publicSuccessMsg:  "Thank you! Your ticket has been submitted and our team will review it shortly.",
		},
		{
			project:           projects.Project{Name: "Alquran.ai Console", Slug: "alquran-ai-console", Status: constants.ProjectStatusMaintain, Priority: constants.PriorityMedium, CreatedBy: admin.ID},
			publicTitle:       "Submit a ticket — Alquran.ai Console",
			publicDescription: "Report an issue or request a feature for the Alquran.ai Console.",
			publicSuccessMsg:  "Thank you! Your ticket has been submitted and our team will review it shortly.",
		},
		{
			project:           projects.Project{Name: "Sadana Gadai Syariah", Slug: "sadana-gadai-syariah", Status: constants.ProjectStatusMaintain, Priority: constants.PriorityLow, CreatedBy: admin.ID},
			publicTitle:       "Submit a ticket — Sadana Gadai Syariah",
			publicDescription: "Report an issue or request a feature for Sadana Gadai Syariah.",
			publicSuccessMsg:  "Thank you! Your ticket has been submitted and our team will review it shortly.",
		},
	}

	for _, s := range seeds {
		var existing projects.Project
		if db.Where("slug = ?", s.project.Slug).First(&existing).Error != nil {
			s.project.PublicTicketEnabled = true
			s.project.PublicTicketTitle = &s.publicTitle
			s.project.PublicTicketDescription = &s.publicDescription
			s.project.PublicTicketSuccessMessage = &s.publicSuccessMsg
			db.Create(&s.project)
			fmt.Printf("Created project: %s\n", s.project.Name)
		} else {
			// Ensure public ticket submission is enabled on existing rows
			db.Model(&existing).Updates(map[string]any{
				"public_ticket_enabled":         true,
				"public_ticket_title":           s.publicTitle,
				"public_ticket_description":     s.publicDescription,
				"public_ticket_success_message": s.publicSuccessMsg,
			})
			fmt.Printf("Updated project: %s\n", s.project.Name)
		}
	}

	// Add developer to projects
	var dev users.User
	db.Where("email = ?", "dev1@devportal.com").First(&dev)
	var proj projects.Project
	db.Where("slug = ?", "belanja-smart").First(&proj)

	var existingPD projects.ProjectDeveloper
	if db.Where("project_id = ? AND developer_id = ?", proj.ID, dev.ID).First(&existingPD).Error != nil {
		db.Create(&projects.ProjectDeveloper{ProjectID: proj.ID, DeveloperID: dev.ID, RoleInProject: "developer", JoinedAt: time.Now()})
	}
}

func seedTickets(db *gorm.DB) {
	var client, reporter, dev users.User
	db.Where("email = ?", "client@example.com").First(&client)
	db.Where("email = ?", "reporter@example.com").First(&reporter)
	db.Where("email = ?", "dev1@devportal.com").First(&dev)

	var proj projects.Project
	db.Where("slug = ?", "belanja-smart").First(&proj)

	if proj.ID == 0 {
		return
	}

	ticketData := []tickets.Ticket{
		{TicketNumber: "TKT-1-0001", ProjectID: proj.ID, Title: "Login page returns 500 error", Type: constants.TicketTypeBug, Status: constants.TicketStatusNew, Priority: constants.PriorityHigh, CreatedBy: &client.ID},
		{TicketNumber: "TKT-1-0002", ProjectID: proj.ID, Title: "Database connection timeout", Type: constants.TicketTypeError, Status: constants.TicketStatusAssigned, Priority: constants.PriorityUrgent, CreatedBy: &reporter.ID, PrimaryAssigneeID: &dev.ID},
		{TicketNumber: "TKT-1-0003", ProjectID: proj.ID, Title: "Add export to PDF feature", Type: constants.TicketTypeFeatureRequest, Status: constants.TicketStatusInProgress, Priority: constants.PriorityMedium, CreatedBy: &client.ID, PrimaryAssigneeID: &dev.ID},
		{TicketNumber: "TKT-1-0004", ProjectID: proj.ID, Title: "Update SSL certificates", Type: constants.TicketTypeMaintenance, Status: constants.TicketStatusNew, Priority: constants.PriorityLow, CreatedBy: &reporter.ID},
		{TicketNumber: "TKT-1-0005", ProjectID: proj.ID, Title: "Payment gateway integration blocked", Type: constants.TicketTypeBug, Status: constants.TicketStatusBlocked, Priority: constants.PriorityHigh, CreatedBy: &client.ID, PrimaryAssigneeID: &dev.ID},
		{TicketNumber: "TKT-1-0006", ProjectID: proj.ID, Title: "Critical production outage", Type: constants.TicketTypeBug, Status: constants.TicketStatusNew, Priority: constants.PriorityUrgent, CreatedBy: &reporter.ID},
	}

	for _, t := range ticketData {
		var existing tickets.Ticket
		if db.Where("ticket_number = ?", t.TicketNumber).First(&existing).Error != nil {
			if err := db.Create(&t).Error; err != nil {
				fmt.Printf("Failed to create ticket %s: %v\n", t.TicketNumber, err)
				continue
			}
			fmt.Printf("Created ticket: %s\n", t.Title)

			// Add assignee for assigned tickets
			if t.PrimaryAssigneeID != nil {
				db.Create(&tickets.TicketAssignee{TicketID: t.ID, DeveloperID: *t.PrimaryAssigneeID, AssignedBy: 1, AssignedAt: time.Now()})
			}

			// Add activity log
			db.Create(&activity.TicketActivity{TicketID: t.ID, UserID: t.CreatedBy, Action: constants.ActionCreated, CreatedAt: time.Now()})
		}
	}

	// Add sample comments
	var ticket tickets.Ticket
	db.Where("ticket_number = ?", "TKT-1-0003").First(&ticket)
	if ticket.ID > 0 {
		var existingComment comments.TicketComment
		if db.Where("ticket_id = ?", ticket.ID).First(&existingComment).Error != nil {
			db.Create(&comments.TicketComment{TicketID: ticket.ID, UserID: dev.ID, Comment: "Started working on the PDF export feature. Will use wkhtmltopdf.", Visibility: "public"})
			db.Create(&comments.TicketComment{TicketID: ticket.ID, UserID: client.ID, Comment: "Please make sure it includes the company logo in the header.", Visibility: "public"})
		}
	}

	// Add sample worklogs
	if ticket.ID > 0 {
		var existingWorklog worklogs.TicketWorklog
		if db.Where("ticket_id = ?", ticket.ID).First(&existingWorklog).Error != nil {
			db.Create(&worklogs.TicketWorklog{TicketID: ticket.ID, DeveloperID: dev.ID, DurationMinutes: 120, WorkDate: time.Now().AddDate(0, 0, -1), Description: strPtr("Initial implementation of PDF generation")})
			db.Create(&worklogs.TicketWorklog{TicketID: ticket.ID, DeveloperID: dev.ID, DurationMinutes: 90, WorkDate: time.Now(), Description: strPtr("Added header and footer templates")})
		}
	}
}

func strPtr(s string) *string {
	return &s
}
