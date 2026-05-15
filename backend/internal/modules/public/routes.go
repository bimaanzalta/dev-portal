package public

import (
	"time"

	"github.com/dev-portal/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

// 5 submissions per 10 minutes per IP+project
var rateLimiter = middleware.NewRateLimiter(5, 10*time.Minute)

func RegisterRoutes(r *gin.RouterGroup, handler *Handler) {
	pub := r.Group("/public/projects/:slug")
	{
		pub.GET("", handler.GetProject)
		pub.POST("/tickets", middleware.PublicRateLimit(rateLimiter), handler.SubmitTicket)
	}
}
