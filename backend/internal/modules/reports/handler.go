package reports

import (
	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Dashboard(c *gin.Context) {
	data, err := h.service.GetDashboard()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Dashboard data retrieved", data)
}

func (h *Handler) DeveloperWorkload(c *gin.Context) {
	data, err := h.service.GetDeveloperWorkload()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Developer workload retrieved", data)
}

func (h *Handler) DeveloperPerformance(c *gin.Context) {
	data, err := h.service.GetDeveloperPerformance()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Developer performance retrieved", data)
}

func (h *Handler) ClientDashboard(c *gin.Context) {
	userID, _ := c.Get("user_id")
	data, err := h.service.GetUserDashboard(userID.(uint))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Dashboard data retrieved", data)
}

func (h *Handler) ReporterDashboard(c *gin.Context) {
	userID, _ := c.Get("user_id")
	data, err := h.service.GetUserDashboard(userID.(uint))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Dashboard data retrieved", data)
}

func (h *Handler) TaskSummary(c *gin.Context) {
	data, err := h.service.GetTaskSummary()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "Task summary retrieved", data)
}

func (h *Handler) MyTaskSummary(c *gin.Context) {
	userID, _ := c.Get("user_id")
	data, err := h.service.GetMyTaskSummary(userID.(uint))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Success(c, "My task summary retrieved", data)
}
