package projects

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	projects := r.Group("/projects")
	projects.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	{
		projects.GET("", handler.GetAll)
		projects.GET("/my", handler.GetMy)
		projects.POST("", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Create)
		projects.GET("/:id", handler.GetBySlugOrID)
		projects.PUT("/:id", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Update)
		projects.DELETE("/:id", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper), handler.Delete)
		projects.GET("/:id/developers", handler.GetDevelopers)
		projects.POST("/:id/developers", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.AddDeveloper)
		projects.DELETE("/:id/developers/:developerId", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.RemoveDeveloper)
		projects.GET("/:id/clients", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.GetClients)
		projects.POST("/:id/clients", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.AddClient)
		projects.DELETE("/:id/clients/:clientId", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.RemoveClient)
	}
}
