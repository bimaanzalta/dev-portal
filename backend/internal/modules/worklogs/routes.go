package worklogs

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	group := r.Group("")
	group.Use(middleware.AuthRequired(cfg), middleware.ActiveUserRequired())
	{
		group.GET("/tickets/:id/worklogs", handler.GetByTicketID)
		group.POST("/tickets/:id/worklogs", handler.Create)
		group.GET("/users/:id/worklogs", handler.GetByUserID)
	}
}
