package tickets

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
	var req CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	userID, _ := c.Get("user_id")
	ticket, err := h.service.Create(&req, userID.(uint))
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
	if err := h.service.Assign(uint(id), &req, userID.(uint)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Ticket assigned", nil)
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
