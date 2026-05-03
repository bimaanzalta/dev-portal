package comments

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	tickets := r.Group("/tickets")
	tickets.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired())
	{
		tickets.GET("/:id/comments", handler.GetByTicketID)
		tickets.POST("/:id/comments", handler.Create)
	}
}
