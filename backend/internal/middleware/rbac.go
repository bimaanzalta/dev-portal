package middleware

import (
	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RoleRecord is used internally to avoid importing the roles module
type RoleRecord struct {
	ID   uint   `gorm:"primaryKey"`
	Slug string `gorm:"size:50"`
}

func (RoleRecord) TableName() string {
	return "roles"
}

func RequireRoles(db *gorm.DB, allowedSlugs ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("role_id")
		if !exists {
			response.Forbidden(c, "Access denied")
			c.Abort()
			return
		}

		var role RoleRecord
		if err := db.First(&role, roleID.(uint)).Error; err != nil {
			response.Forbidden(c, "Access denied")
			c.Abort()
			return
		}

		for _, slug := range allowedSlugs {
			if role.Slug == slug {
				c.Set("role_slug", role.Slug)
				c.Next()
				return
			}
		}

		response.Forbidden(c, "You do not have permission to perform this action")
		c.Abort()
	}
}
