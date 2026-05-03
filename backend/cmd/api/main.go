package main

import (
	"fmt"
	"log"
	"os"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/database"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/modules/auth"
	"github.com/dev-portal/backend/internal/modules/comments"
	"github.com/dev-portal/backend/internal/modules/discord"
	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/reports"
	"github.com/dev-portal/backend/internal/modules/tickets"
	"github.com/dev-portal/backend/internal/modules/users"
	"github.com/dev-portal/backend/internal/modules/worklogs"
	"github.com/dev-portal/backend/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file in development
	if os.Getenv("APP_ENV") != "production" {
		godotenv.Load()
	}

	// Load config
	cfg := config.Load()

	// Init logger
	logger.Init(cfg.App.Env)

	// Connect to database
	db, err := database.Connect(cfg.DB, cfg.App.Env)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize repositories
	userRepo := users.NewRepository(db)
	projectRepo := projects.NewRepository(db)
	ticketRepo := tickets.NewRepository(db)
	activityRepo := activity.NewRepository(db)
	commentRepo := comments.NewRepository(db)
	worklogRepo := worklogs.NewRepository(db)
	discordRepo := discord.NewRepository(db)

	// Initialize services
	authService := auth.NewService(cfg, userRepo)
	userService := users.NewService(userRepo)
	projectService := projects.NewService(projectRepo)
	ticketService := tickets.NewService(ticketRepo, activityRepo)
	commentService := comments.NewService(commentRepo, activityRepo)
	worklogService := worklogs.NewService(worklogRepo, activityRepo)
	discordService := discord.NewService(discordRepo, cfg.Discord.GlobalWebhookURL)
	reportService := reports.NewService(db, projectRepo, ticketRepo, userRepo, worklogRepo)

	// Initialize handlers
	authHandler := auth.NewHandler(authService, cfg)
	userHandler := users.NewHandler(userService)
	projectHandler := projects.NewHandler(projectService)
	ticketHandler := tickets.NewHandler(ticketService)
	commentHandler := comments.NewHandler(commentService)
	worklogHandler := worklogs.NewHandler(worklogService)
	discordHandler := discord.NewHandler(discordService)
	reportHandler := reports.NewHandler(reportService)

	// Setup Gin
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS(cfg.Frontend.URL))

	// API routes
	api := r.Group("/api")

	// Register routes
	auth.RegisterRoutes(api, authHandler, cfg)
	users.RegisterRoutes(api, userHandler, cfg, db)
	projects.RegisterRoutes(api, projectHandler, cfg, db)
	tickets.RegisterRoutes(api, ticketHandler, cfg, db)
	comments.RegisterRoutes(api, commentHandler, cfg)
	worklogs.RegisterRoutes(api, worklogHandler, cfg)
	discord.RegisterRoutes(api, discordHandler, cfg, db)
	reports.RegisterRoutes(api, reportHandler, cfg, db)

	// Keep discord service reference accessible for ticket hooks
	_ = discordService

	// Health check
	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start server
	addr := fmt.Sprintf(":%d", cfg.App.Port)
	logger.Log.Info("starting server", "address", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
