package users

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	users := r.Group("/users")
	users.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	{
		users.GET("", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.GetAll)
		users.POST("", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Create)
		users.GET("/pending", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.GetPending)
		users.GET("/:id", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.GetByID)
		users.POST("/:id/approve", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.Approve)
		users.POST("/:id/reject", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.Reject)
		users.POST("/:id/suspend", middleware.RequireRoles(db, constants.RoleSuperAdmin), handler.Suspend)
		users.POST("/:id/activate", middleware.RequireRoles(db, constants.RoleSuperAdmin), handler.Activate)
		users.PUT("/:id/discord", handler.UpdateDiscord)
		users.PUT("/:id/password", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.SetPassword)
		// Client project access management
		users.GET("/:id/projects", handler.GetProjects)
		users.PUT("/:id/projects", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.SyncProjects)
		// Developer list for ticket assignment (any active internal user)
		users.GET("/developers", handler.GetDevelopers)
	}
}
