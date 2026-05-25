package tasks

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	group := r.Group("/tasks")
	group.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))

	// All four internal roles can read and update status.
	allInternal := []string{
		constants.RoleSuperAdmin,
		constants.RoleLeadDeveloper,
		constants.RoleProjectManager,
		constants.RoleDeveloper,
	}
	// Only managers can create, edit, delete, reassign, or reprioritize.
	managers := []string{
		constants.RoleSuperAdmin,
		constants.RoleLeadDeveloper,
		constants.RoleProjectManager,
	}

	// Static sub-route registered before the /:id wildcard so gin prefers it.
	group.GET("/my", middleware.RequireRoles(db, allInternal...), handler.GetMy)

	group.GET("", middleware.RequireRoles(db, allInternal...), handler.GetAll)
	group.POST("", middleware.RequireRoles(db, managers...), handler.Create)
	group.GET("/:id", middleware.RequireRoles(db, allInternal...), handler.GetByID)
	group.PUT("/:id", middleware.RequireRoles(db, managers...), handler.Update)
	group.DELETE("/:id", middleware.RequireRoles(db, managers...), handler.Delete)
	group.PATCH("/:id/status", middleware.RequireRoles(db, allInternal...), handler.UpdateStatus)
	group.PATCH("/:id/owner", middleware.RequireRoles(db, managers...), handler.UpdateOwner)
	group.PATCH("/:id/priority", middleware.RequireRoles(db, managers...), handler.UpdatePriority)

	// Attachments — all internal roles can read/upload; delete is self-upload or manager
	group.GET("/:id/attachments", middleware.RequireRoles(db, allInternal...), handler.GetAttachments)
	group.POST("/:id/attachments", middleware.RequireRoles(db, allInternal...), handler.UploadAttachment)
	group.GET("/:id/attachments/:attachmentId/download", middleware.RequireRoles(db, allInternal...), handler.DownloadAttachment)
	group.DELETE("/:id/attachments/:attachmentId", middleware.RequireRoles(db, allInternal...), handler.DeleteAttachment)
}
