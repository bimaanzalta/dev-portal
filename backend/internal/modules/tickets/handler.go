package tickets

import (
	"io"
	"mime"
	"mime/multipart"
	"net/http"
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
	var projectID *uint
	if pid := c.Query("project_id"); pid != "" {
		if id, err := strconv.ParseUint(pid, 10, 32); err == nil {
			uid := uint(id)
			projectID = &uid
		}
	}

	var assigneeID *uint
	if aid := c.Query("assignee_id"); aid != "" {
		if id, err := strconv.ParseUint(aid, 10, 32); err == nil {
			uid := uint(id)
			assigneeID = &uid
		}
	}

	var createdBy *uint
	if cid := c.Query("created_by"); cid != "" {
		if id, err := strconv.ParseUint(cid, 10, 32); err == nil {
			uid := uint(id)
			createdBy = &uid
		}
	}

	status := c.Query("status")
	priority := c.Query("priority")
	ticketType := c.Query("type")

	tickets, err := h.service.GetAll(projectID, status, priority, ticketType, assigneeID, createdBy)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Tickets retrieved", tickets)
}

func (h *Handler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")

	contentType := c.ContentType()
	if contentType == "application/json" {
		var req CreateTicketRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request body", nil)
			return
		}
		ticket, err := h.service.Create(&req, userID.(uint))
		if err != nil {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.Created(c, "Ticket created", ticket)
		return
	}

	// Multipart form — ticket fields arrive as form values alongside files.
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		response.BadRequest(c, "Invalid multipart form", nil)
		return
	}
	form := c.Request.MultipartForm

	projectID, _ := strconv.ParseUint(c.PostForm("project_id"), 10, 32)
	if projectID == 0 {
		response.BadRequest(c, "project_id is required", nil)
		return
	}
	title := c.PostForm("title")
	if title == "" {
		response.BadRequest(c, "title is required", nil)
		return
	}
	ticketType := c.PostForm("type")
	if ticketType == "" {
		response.BadRequest(c, "type is required", nil)
		return
	}
	desc := c.PostForm("description")
	var descPtr *string
	if desc != "" {
		descPtr = &desc
	}
	priority := c.PostForm("priority")
	dueDate := c.PostForm("due_date")
	var dueDatePtr *string
	if dueDate != "" {
		dueDatePtr = &dueDate
	}

	req := CreateTicketRequest{
		ProjectID:   uint(projectID),
		Title:       title,
		Description: descPtr,
		Type:        ticketType,
		Priority:    priority,
		DueDate:     dueDatePtr,
	}

	var files []*multipart.FileHeader
	if form.File != nil {
		files = form.File["files"]
	}

	ticket, err := h.service.CreateWithFiles(&req, userID.(uint), files)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Created(c, "Ticket created", ticket)
}

func (h *Handler) GetByTicketNumber(c *gin.Context) {
	param := c.Param("id")
	// Numeric param → look up by DB primary key; otherwise treat as ticket number (e.g. "DEV-001").
	if numericID, err := strconv.ParseUint(param, 10, 32); err == nil {
		ticket, err := h.service.GetByID(uint(numericID))
		if err != nil {
			response.NotFound(c, "Ticket not found")
			return
		}
		response.Success(c, "Ticket retrieved", ticket)
		return
	}
	ticket, err := h.service.GetByTicketNumber(param)
	if err != nil {
		response.NotFound(c, "Ticket not found")
		return
	}
	response.Success(c, "Ticket retrieved", ticket)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	var req UpdateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	userID, _ := c.Get("user_id")
	ticket, err := h.service.Update(uint(id), &req, userID.(uint))
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket updated", ticket)
}

func (h *Handler) Assign(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	var req AssignTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Developer IDs are required", nil)
		return
	}

	userID, _ := c.Get("user_id")
	detail, err := h.service.Assign(uint(id), &req, userID.(uint))
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket assigned", detail)
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Status is required", nil)
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.UpdateStatus(uint(id), req.Status, userID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket status updated", nil)
}

func (h *Handler) UpdatePriority(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	var req UpdatePriorityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Priority is required", nil)
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.UpdatePriority(uint(id), req.Priority, userID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket priority updated", nil)
}

func (h *Handler) Close(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.Close(uint(id), userID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket closed", nil)
}

func (h *Handler) Reopen(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.Reopen(uint(id), userID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket reopened", nil)
}

// --- Attachment handlers ---

func (h *Handler) GetAttachments(c *gin.Context) {
	ticketID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}
	attachments, err := h.service.GetAttachments(uint(ticketID))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Attachments retrieved", attachments)
}

func (h *Handler) UploadAttachment(c *gin.Context) {
	ticketID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file field is required", nil)
		return
	}
	userID, _ := c.Get("user_id")
	att, err := h.service.UploadAttachment(uint(ticketID), userID.(uint), fh)
	if err != nil {
		if err == apperrors.ErrNotFound {
			response.NotFound(c, "Ticket not found")
			return
		}
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Created(c, "Attachment uploaded", att)
}

func (h *Handler) DownloadAttachment(c *gin.Context) {
	attID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid attachment ID", nil)
		return
	}
	att, err := h.service.DownloadAttachment(uint(attID))
	if err != nil {
		response.NotFound(c, "Attachment not found")
		return
	}
	rc, size, err := h.service.storageSvc.Open(att.FileName)
	if err != nil {
		response.NotFound(c, "File not found on server")
		return
	}
	defer rc.Close()

	contentDisp := mime.FormatMediaType("attachment", map[string]string{"filename": att.OriginalName})
	c.Header("Content-Disposition", contentDisp)
	c.Header("Content-Type", att.MimeType)
	c.Header("Content-Length", strconv.FormatInt(size, 10))
	c.Status(http.StatusOK)
	io.Copy(c.Writer, rc)
}

func (h *Handler) DeleteAttachment(c *gin.Context) {
	ticketID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ticket ID", nil)
		return
	}
	attID, err := strconv.ParseUint(c.Param("attachmentId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid attachment ID", nil)
		return
	}
	userID, _ := c.Get("user_id")
	if err := h.service.DeleteAttachment(uint(ticketID), uint(attID), userID.(uint)); err != nil {
		if err == apperrors.ErrNotFound {
			response.NotFound(c, "Attachment not found")
			return
		}
		response.InternalError(c)
		return
	}
	response.Success(c, "Attachment deleted", nil)
}

// GetMy returns tickets created by the current user (for client/reporter portals).
func (h *Handler) GetMy(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := userID.(uint)

	var projectID *uint
	if pid := c.Query("project_id"); pid != "" {
		if id, err := strconv.ParseUint(pid, 10, 32); err == nil {
			v := uint(id)
			projectID = &v
		}
	}

	tickets, err := h.service.GetAll(projectID, "", "", "", nil, &uid)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Tickets retrieved", tickets)
}
