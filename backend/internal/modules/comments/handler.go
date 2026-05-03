package comments

import (
	"strconv"

	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetByTicketID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	// Only internal users can see internal comments
	roleSlug, _ := c.Get("role_slug")
	includeInternal := false
	if slug, ok := roleSlug.(string); ok {
		includeInternal = slug != constants.RoleClient
	}

	commentList, err := h.service.GetByTicketID(uint(id), includeInternal)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Comments retrieved", commentList)
}

func (h *Handler) Create(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Comment is required", nil)
		return
	}

	userID, _ := c.Get("user_id")
	comment, err := h.service.Create(uint(id), userID.(uint), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Comment added", comment)
}
