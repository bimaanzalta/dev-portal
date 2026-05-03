package tickets

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	tickets := r.Group("/tickets")
	tickets.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired())
	{
		tickets.GET("", handler.GetAll)
		tickets.POST("", handler.Create)
		tickets.GET("/:id", handler.GetByTicketNumber)
		tickets.PUT("/:id", handler.Update)
		tickets.POST("/:id/assign", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Assign)
		tickets.POST("/:id/status", handler.UpdateStatus)
		tickets.POST("/:id/priority", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.UpdatePriority)
		tickets.POST("/:id/close", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Close)
		tickets.POST("/:id/reopen", handler.Reopen)
	}
}
