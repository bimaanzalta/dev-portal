package auth

import (
	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	auth := r.Group("/auth")
	{
		auth.POST("/login", handler.Login)
		auth.GET("/github/login", handler.GitHubLogin)
		auth.GET("/github/callback", handler.GitHubCallback)
		auth.GET("/me", middleware.AuthRequired(cfg), handler.Me)
		auth.POST("/logout", middleware.AuthRequired(cfg), handler.Logout)
	}
}
