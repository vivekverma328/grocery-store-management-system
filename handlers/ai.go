package handlers

import (
	"net/http"

	"github.com/vivekverma328/grocery-store-management-system/services"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type AIHandler struct {
	aiService        *services.AIService
	dashboardService *services.DashboardService
}

func NewAIHandler(aiService *services.AIService, dashboardService *services.DashboardService) *AIHandler {
	return &AIHandler{
		aiService:        aiService,
		dashboardService: dashboardService,
	}
}

func (h *AIHandler) GenerateStoreSummary(w http.ResponseWriter, r *http.Request) {
	stats, err := h.dashboardService.GetStats()
	if err != nil {
		utils.HandleError(w, err)
		return
	}

	summary := h.aiService.GenerateStoreSummary(stats)

	utils.JSON(w, http.StatusOK, utils.APIResponse{
		Status:  "success",
		Message: "AI store summary generated successfully",
		Data:    summary,
	})
}
