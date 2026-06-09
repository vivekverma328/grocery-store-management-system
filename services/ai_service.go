package services

import (
	"fmt"

	"github.com/vivekverma328/grocery-store-management-system/models"
)

type AIService struct{}

func NewAIService() *AIService {
	return &AIService{}
}

func (s *AIService) GenerateStoreSummary(stats models.DashboardStats) models.AISummaryResponse {
	summary := fmt.Sprintf(
		"Your store currently has %d products and %d total orders. "+
			"%d orders are pending and %d orders have been delivered. "+
			"There are %d low-stock products. "+
			"Total delivered revenue is ₹%.2f. ",
		stats.TotalProducts,
		stats.TotalOrders,
		stats.PendingOrders,
		stats.DeliveredOrders,
		stats.LowStockItems,
		stats.Revenue,
	)

	if stats.PendingOrders > 0 {
		summary += "Focus on processing pending orders. "
	}

	if stats.LowStockItems > 0 {
		summary += "Some products are low on stock, so restocking should be prioritized. "
	}

	if stats.Revenue == 0 {
		summary += "No delivered revenue has been recorded yet."
	} else {
		summary += "Revenue is being generated from delivered orders."
	}

	return models.AISummaryResponse{
		Summary: summary,
	}
}
