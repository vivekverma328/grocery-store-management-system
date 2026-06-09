package services

import (
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type OrderRepository interface {
	PlaceOrder(userID int) (models.Order, error)
	GetOrdersByUserID(userID int) ([]models.Order, error)
	GetAllOrders() ([]models.Order, error)
	UpdateOrderStatus(orderID int, status string) (models.Order, error)
}

type OrderService struct {
	repo OrderRepository
}

func NewOrderService(repo OrderRepository) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

func (s *OrderService) PlaceOrder(userID int) (models.Order, error) {
	if userID <= 0 {
		return models.Order{}, utils.ErrBadRequest("Invalid user ID")
	}

	return s.repo.PlaceOrder(userID)
}

func (s *OrderService) GetOrdersByUserID(userID int) ([]models.Order, error) {
	if userID <= 0 {
		return nil, utils.ErrBadRequest("Invalid user ID")
	}

	return s.repo.GetOrdersByUserID(userID)
}

func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return s.repo.GetAllOrders()
}

func (s *OrderService) UpdateOrderStatus(orderID int, req models.UpdateOrderStatusRequest) (models.Order, error) {
	if orderID <= 0 {
		return models.Order{}, utils.ErrBadRequest("Invalid order ID")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return models.Order{}, utils.ErrBadRequest(err.Error())
	}

	allowedStatuses := map[string]bool{
		"pending":   true,
		"packed":    true,
		"delivered": true,
		"cancelled": true,
	}

	if !allowedStatuses[req.Status] {
		return models.Order{}, utils.ErrBadRequest("Invalid order status")
	}

	return s.repo.UpdateOrderStatus(orderID, req.Status)
}
