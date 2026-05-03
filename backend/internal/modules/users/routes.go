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
	users.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired())
	{
		users.GET("", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.GetAll)
		users.GET("/pending", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.GetPending)
		users.POST("/:id/approve", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.Approve)
		users.POST("/:id/reject", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.Reject)
		users.POST("/:id/suspend", middleware.RequireRoles(db, constants.RoleSuperAdmin), handler.Suspend)
		users.POST("/:id/activate", middleware.RequireRoles(db, constants.RoleSuperAdmin), handler.Activate)
		users.PUT("/:id/discord", handler.UpdateDiscord)
	}
}
