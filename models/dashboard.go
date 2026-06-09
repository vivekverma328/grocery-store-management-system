package models

type DashboardStats struct {
	TotalProducts   int     `json:"total_products"`
	TotalOrders     int     `json:"total_orders"`
	PendingOrders   int     `json:"pending_orders"`
	DeliveredOrders int     `json:"delivered_orders"`
	LowStockItems   int     `json:"low_stock_items"`
	Revenue         float64 `json:"revenue"`
}
