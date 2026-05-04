package reports

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	reports := r.Group("/reports")
	reports.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	{
		reports.GET("/dashboard", handler.Dashboard)
		reports.GET("/developer-workload", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.DeveloperWorkload)
		reports.GET("/developer-performance", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.DeveloperPerformance)
		reports.GET("/client-dashboard", middleware.RequireRoles(db, constants.RoleClient), handler.ClientDashboard)
		reports.GET("/reporter-dashboard", middleware.RequireRoles(db, constants.RoleReporter), handler.ReporterDashboard)
		reports.GET("/task-summary", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.TaskSummary)
		reports.GET("/my-task-summary", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager, constants.RoleDeveloper), handler.MyTaskSummary)
	}
}
