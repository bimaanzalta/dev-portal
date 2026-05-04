package discord

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	settings := r.Group("/settings/discord-webhooks")
	settings.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	settings.Use(middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper))
	{
		settings.GET("", handler.GetAll)
		settings.POST("", handler.Create)
		settings.PUT("/:id", handler.Update)
		settings.POST("/:id/test", handler.Test)
	}
}
