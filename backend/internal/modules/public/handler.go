package public

import (
	"mime/multipart"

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

func (h *Handler) GetProject(c *gin.Context) {
	slug := c.Param("slug")
	project, err := h.service.GetPublicProject(slug)
	if err == apperrors.ErrNotFound {
		response.NotFound(c, "Project not found or public submissions are disabled")
		return
	}
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Project retrieved", project)
}

func (h *Handler) SubmitTicket(c *gin.Context) {
	slug := c.Param("slug")

	var req PublicTicketRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, "reporter_name, reporter_email, title, type, and description are required", nil)
		return
	}

	// Honeypot: silently accept but don't persist
	if req.WebsiteURL != "" {
		response.Created(c, "Ticket submitted", nil)
		return
	}

	files, _ := c.MultipartForm()
	var fileHeaders []*multipart.FileHeader
	if files != nil {
		if fhs, ok := files.File["attachments[]"]; ok {
			fileHeaders = fhs
		}
	}

	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	result, err := h.service.SubmitTicket(slug, &req, fileHeaders, ip, userAgent)
	if err == apperrors.ErrNotFound {
		response.NotFound(c, "Project not found or public submissions are disabled")
		return
	}
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Ticket submitted successfully", result)
}
