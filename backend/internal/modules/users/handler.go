package users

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

func (h *Handler) GetAll(c *gin.Context) {
	users, err := h.service.GetAllUsers()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Users retrieved", users)
}

func (h *Handler) GetPending(c *gin.Context) {
	users, err := h.service.GetPendingUsers()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Pending users retrieved", users)
}

func (h *Handler) Approve(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	var req ApproveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Role ID is required", nil)
		return
	}

	approverID, _ := c.Get("user_id")
	if err := h.service.ApproveUser(uint(id), req.RoleID, approverID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "User approved successfully", nil)
}

func (h *Handler) Reject(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	rejectorID, _ := c.Get("user_id")
	if err := h.service.RejectUser(uint(id), rejectorID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "User rejected", nil)
}

func (h *Handler) Suspend(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	if err := h.service.SuspendUser(uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "User suspended", nil)
}

func (h *Handler) Activate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	if err := h.service.ActivateUser(uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "User activated", nil)
}

func (h *Handler) UpdateDiscord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	var req UpdateDiscordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	if err := h.service.UpdateDiscord(uint(id), &req); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Discord info updated", nil)
}
