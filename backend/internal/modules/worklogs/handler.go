package worklogs

import (
	"strconv"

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

	worklogList, err := h.service.GetByTicketID(uint(id))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Worklogs retrieved", worklogList)
}

func (h *Handler) Create(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	var req CreateWorklogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	userID, _ := c.Get("user_id")
	worklog, err := h.service.Create(uint(id), userID.(uint), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Worklog added", worklog)
}

func (h *Handler) GetByUserID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	worklogList, err := h.service.GetByDeveloperID(uint(id))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "User worklogs retrieved", worklogList)
}
