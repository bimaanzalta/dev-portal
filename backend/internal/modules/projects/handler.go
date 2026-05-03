package projects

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
	status := c.Query("status")
	projects, err := h.service.GetAll(status)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Success(c, "Projects retrieved", projects)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	userID, _ := c.Get("user_id")
	project, err := h.service.Create(&req, userID.(uint))
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Project created", project)
}

func (h *Handler) GetBySlugOrID(c *gin.Context) {
	param := c.Param("id")
	// If the param is a pure integer, look up by ID; otherwise treat as slug.
	if numericID, err := strconv.ParseUint(param, 10, 32); err == nil {
		project, err := h.service.GetByID(uint(numericID))
		if err != nil {
			response.NotFound(c, "Project not found")
			return
		}
		response.Success(c, "Project retrieved", project)
		return
	}
	project, err := h.service.GetBySlug(param)
	if err != nil {
		response.NotFound(c, "Project not found")
		return
	}
	response.Success(c, "Project retrieved", project)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid project ID", nil)
		return
	}

	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	project, err := h.service.Update(uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Project updated", project)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid project ID", nil)
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		response.NotFound(c, "Project not found")
		return
	}

	response.Success(c, "Project deleted", nil)
}

func (h *Handler) GetDevelopers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid project ID", nil)
		return
	}

	developers, err := h.service.GetDevelopers(uint(id))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Project developers retrieved", developers)
}

func (h *Handler) AddDeveloper(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid project ID", nil)
		return
	}

	var req AddDeveloperRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Developer ID is required", nil)
		return
	}

	if err := h.service.AddDeveloper(uint(id), &req); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Developer added to project", nil)
}

func (h *Handler) RemoveDeveloper(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid project ID", nil)
		return
	}

	devID, err := strconv.ParseUint(c.Param("developerId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid developer ID", nil)
		return
	}

	if err := h.service.RemoveDeveloper(uint(id), uint(devID)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Developer removed from project", nil)
}
