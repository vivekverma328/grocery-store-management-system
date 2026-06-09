package repository

import (
	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type DashboardRepository struct{}

func NewDashboardRepository() *DashboardRepository {
	return &DashboardRepository{}
}

func (r *DashboardRepository) GetStats() (models.DashboardStats, error) {
	var stats models.DashboardStats

	err := database.DB.QueryRow(`
		SELECT COUNT(*)
		FROM products
	`).Scan(&stats.TotalProducts)

	if err != nil {
		return stats, utils.ErrInternal("failed to fetch total products")
	}

	err = database.DB.QueryRow(`
		SELECT COUNT(*)
		FROM orders
	`).Scan(&stats.TotalOrders)

	if err != nil {
		return stats, utils.ErrInternal("failed to fetch total orders")
	}

	err = database.DB.QueryRow(`
		SELECT COUNT(*)
		FROM orders
		WHERE status = 'pending'
	`).Scan(&stats.PendingOrders)

	if err != nil {
		return stats, utils.ErrInternal("failed to fetch pending orders")
	}

	err = database.DB.QueryRow(`
		SELECT COUNT(*)
		FROM orders
		WHERE status = 'delivered'
	`).Scan(&stats.DeliveredOrders)

	if err != nil {
		return stats, utils.ErrInternal("failed to fetch delivered orders")
	}

	err = database.DB.QueryRow(`
		SELECT COUNT(*)
		FROM products
		WHERE stock < 5
	`).Scan(&stats.LowStockItems)

	if err != nil {
		return stats, utils.ErrInternal("failed to fetch low stock items")
	}

	err = database.DB.QueryRow(`
		SELECT COALESCE(SUM(total_amount), 0)
		FROM orders
		WHERE status = 'delivered'
	`).Scan(&stats.Revenue)

	if err != nil {
		return stats, utils.ErrInternal("failed to fetch revenue")
	}

	return stats, nil
}
