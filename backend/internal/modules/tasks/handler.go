package tasks

import (
	"errors"
	"mime/multipart"
	"strconv"

	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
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
	callerID, _ := c.Get("user_id")
	callerRole, _ := c.Get("role_slug")

	var projectID *uint
	if pid := c.Query("project_id"); pid != "" {
		if id, err := strconv.ParseUint(pid, 10, 32); err == nil {
			v := uint(id)
			projectID = &v
		}
	}
	status := c.Query("status")
	priority := c.Query("priority")

	tasks, err := h.service.GetAll(callerID.(uint), callerRole.(string), projectID, status, priority)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Tasks retrieved", tasks)
}

func (h *Handler) GetMy(c *gin.Context) {
	callerID, _ := c.Get("user_id")
	status := c.Query("status")
	priority := c.Query("priority")

	tasks, err := h.service.GetMy(callerID.(uint), status, priority)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Tasks retrieved", tasks)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error(), nil)
		return
	}

	var files []*multipart.FileHeader
	if mf, err := c.MultipartForm(); err == nil && mf != nil {
		if fhs, ok := mf.File["attachments[]"]; ok {
			files = fhs
		}
	}

	callerID, _ := c.Get("user_id")
	task, err := h.service.CreateWithFiles(&req, callerID.(uint), files)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Created(c, "Task created", task)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}

	task, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "Task not found")
		return
	}
	response.Success(c, "Task retrieved", task)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}

	var req UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	callerID, _ := c.Get("user_id")
	callerRole, _ := c.Get("role_slug")
	task, err := h.service.Update(uint(id), &req, callerID.(uint), callerRole.(string))
	if err := mapServiceError(c, err); err != nil {
		return
	}
	response.Success(c, "Task updated", task)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}

	callerRole, _ := c.Get("role_slug")
	if err := h.service.Delete(uint(id), callerRole.(string)); err != nil {
		mapServiceError(c, err) //nolint:errcheck
		return
	}
	response.Success(c, "Task deleted", nil)
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}

	var req UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Status is required", nil)
		return
	}

	callerID, _ := c.Get("user_id")
	callerRole, _ := c.Get("role_slug")
	task, err := h.service.UpdateStatus(uint(id), req.Status, callerID.(uint), callerRole.(string))
	if err := mapServiceError(c, err); err != nil {
		return
	}
	response.Success(c, "Task status updated", task)
}

func (h *Handler) UpdateOwner(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}

	var req UpdateTaskOwnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	callerRole, _ := c.Get("role_slug")
	task, err := h.service.UpdateOwner(uint(id), req.OwnerID, callerRole.(string))
	if err := mapServiceError(c, err); err != nil {
		return
	}
	response.Success(c, "Task owner updated", task)
}

func (h *Handler) UpdatePriority(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}

	var req UpdateTaskPriorityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Priority is required", nil)
		return
	}

	callerRole, _ := c.Get("role_slug")
	task, err := h.service.UpdatePriority(uint(id), req.Priority, callerRole.(string))
	if err := mapServiceError(c, err); err != nil {
		return
	}
	response.Success(c, "Task priority updated", task)
}

// --- Attachment handlers ---

func (h *Handler) GetAttachments(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}
	list, err := h.service.GetAttachments(uint(id))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Attachments retrieved", list)
}

func (h *Handler) UploadAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "File is required", nil)
		return
	}
	callerID, _ := c.Get("user_id")
	att, err := h.service.UploadAttachment(uint(id), callerID.(uint), fh)
	if err := mapServiceError(c, err); err != nil {
		return
	}
	response.Created(c, "Attachment uploaded", att)
}

func (h *Handler) DownloadAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}
	attID, err := strconv.ParseUint(c.Param("attachmentId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid attachment ID", nil)
		return
	}

	att, err := h.service.DownloadAttachment(uint(attID))
	if err != nil {
		response.NotFound(c, "Attachment not found")
		return
	}
	if att.TaskID != uint(id) {
		response.NotFound(c, "Attachment not found")
		return
	}
	c.FileAttachment(att.FilePath, att.OriginalName)
}

func (h *Handler) DeleteAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid task ID", nil)
		return
	}
	attID, err := strconv.ParseUint(c.Param("attachmentId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid attachment ID", nil)
		return
	}
	callerID, _ := c.Get("user_id")
	callerRole, _ := c.Get("role_slug")
	if err := h.service.DeleteAttachment(uint(id), uint(attID), callerID.(uint), callerRole.(string)); err != nil {
		mapServiceError(c, err) //nolint:errcheck
		return
	}
	response.Success(c, "Attachment deleted", nil)
}

// mapServiceError maps service-layer errors to appropriate HTTP responses.
// Returns a non-nil error sentinel if it wrote a response so callers know to stop.
func mapServiceError(c *gin.Context, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		response.NotFound(c, "Task not found")
	case errors.Is(err, apperrors.ErrForbidden):
		response.Forbidden(c, "You do not have permission to perform this action")
	default:
		response.BadRequest(c, err.Error(), nil)
	}
	return err
}
