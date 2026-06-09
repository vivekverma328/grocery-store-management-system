package handlers

import (
	"net/http"

	"github.com/vivekverma328/grocery-store-management-system/services"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type DashboardHandler struct {
	dashboardService *services.DashboardService
}

func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{
		dashboardService: dashboardService,
	}
}

func (h *DashboardHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.dashboardService.GetStats()
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status: "success",
		Data:   stats,
	})
}
