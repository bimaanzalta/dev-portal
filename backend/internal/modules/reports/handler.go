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
