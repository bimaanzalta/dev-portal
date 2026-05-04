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

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	user, err := h.service.GetUserByID(uint(id))
	if err != nil {
		response.NotFound(c, "User not found")
		return
	}

	response.Success(c, "User retrieved", user)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error(), nil)
		return
	}

	createdBy, _ := c.Get("user_id")
	user, err := h.service.CreateUser(&req, createdBy.(uint))
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "User created successfully", user)
}

// GetProjects returns the projects assigned to a client user.
func (h *Handler) GetProjects(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	projects, err := h.service.GetUserProjects(uint(id))
	if err != nil {
		response.InternalError(c)
		return
	}

	response.Success(c, "Projects retrieved", projects)
}

// SyncProjects replaces the project access list for a client user.
func (h *Handler) SyncProjects(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	var req SyncProjectsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "project_ids is required", nil)
		return
	}

	updatedBy, _ := c.Get("user_id")
	if err := h.service.SyncUserProjects(uint(id), req.ProjectIDs, updatedBy.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Project access updated", nil)
}

// GetDevelopers returns all active users with the Developer role.
func (h *Handler) GetDevelopers(c *gin.Context) {
	devs, err := h.service.GetDevelopers()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Developers retrieved", devs)
}

func (h *Handler) SetPassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", nil)
		return
	}

	var req SetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Password is required (min 8 chars)", nil)
		return
	}

	if err := h.service.SetPassword(uint(id), &req); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Password updated successfully", nil)
}
