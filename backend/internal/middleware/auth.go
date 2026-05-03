package middleware

import (
	"strings"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/dev-portal/backend/internal/pkg/security"
	"github.com/gin-gonic/gin"
)

func AuthRequired(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractToken(c)
		if tokenString == "" {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		claims, err := security.ValidateToken(cfg.JWT.Secret, tokenString)
		if err != nil {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role_id", claims.RoleID)
		c.Set("user_status", claims.Status)
		c.Next()
	}
}

func ActiveUserRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		status, exists := c.Get("user_status")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		if status.(string) != constants.UserStatusActive {
			response.Forbidden(c, "Account is not active")
			c.Abort()
			return
		}
		c.Next()
	}
}

func extractToken(c *gin.Context) string {
	if token, err := c.Cookie("token"); err == nil && token != "" {
		return token
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	return ""
}
