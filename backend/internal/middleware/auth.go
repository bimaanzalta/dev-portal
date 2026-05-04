package middleware

import (
	"strings"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/dev-portal/backend/internal/pkg/security"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

// userStatusRecord is a minimal struct to read the live user status from DB.
// ID must be present so GORM knows the primary key and generates WHERE id = ?.
type userStatusRecord struct {
	ID     uint   `gorm:"primaryKey"`
	Status string
}

func (userStatusRecord) TableName() string { return "users" }

// ActiveUserRequired checks the user's current status in the database.
// Using a live DB lookup (instead of the JWT claim) ensures that approval,
// suspension, or soft-delete changes take effect immediately without requiring
// the user to log out and back in.
func ActiveUserRequired(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		var rec userStatusRecord
		if err := db.Select("status").First(&rec, userID.(uint)).Error; err != nil {
			// User not found (soft-deleted or never existed)
			response.Unauthorized(c, "Account not found")
			c.Abort()
			return
		}

		if rec.Status != constants.UserStatusActive {
			response.Forbidden(c, "Account is not active")
			c.Abort()
			return
		}

		// Keep context status in sync with live value
		c.Set("user_status", rec.Status)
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
