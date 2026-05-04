package comments

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config, db *gorm.DB) {
	tickets := r.Group("/tickets")
	tickets.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired(db))
	{
		tickets.GET("/:id/comments", handler.GetByTicketID)
		tickets.POST("/:id/comments", handler.Create)
	}
}
