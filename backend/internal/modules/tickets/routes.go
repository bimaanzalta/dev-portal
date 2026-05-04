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
	tickets.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	{
		tickets.GET("", handler.GetAll)
		tickets.GET("/my", handler.GetMy)
		tickets.POST("", handler.Create)
		tickets.GET("/:id", handler.GetByTicketNumber)
		tickets.PUT("/:id", handler.Update)
		tickets.POST("/:id/assign", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Assign)
		tickets.POST("/:id/status", handler.UpdateStatus)
		tickets.POST("/:id/priority", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.UpdatePriority)
		tickets.POST("/:id/close", middleware.RequireRoles(db, constants.RoleSuperAdmin, constants.RoleLeadDeveloper, constants.RoleProjectManager), handler.Close)
		tickets.POST("/:id/reopen", handler.Reopen)

		// Attachment sub-routes
		tickets.GET("/:id/attachments", handler.GetAttachments)
		tickets.POST("/:id/attachments", handler.UploadAttachment)
		tickets.DELETE("/:id/attachments/:attachmentId", handler.DeleteAttachment)
	}

	// Download route is top-level so clients only need an attachment ID, not the ticket ID.
	attachments := r.Group("/attachments")
	attachments.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	{
		attachments.GET("/:id/download", handler.DownloadAttachment)
	}
}
