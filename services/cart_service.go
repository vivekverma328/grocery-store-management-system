package services

import (
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type CartRepository interface {
	AddItemToCart(userID int, req models.AddCartItemRequest) error
	GetCart(userID int) (models.CartResponse, error)
	RemoveItemFromCart(userID int, itemID int) error
	GetProductStock(productID int) (int, error)
}

type CartService struct {
	repo CartRepository
}

func NewCartService(repo CartRepository) *CartService {
	return &CartService{
		repo: repo,
	}
}

func (s *CartService) AddItemToCart(userID int, req models.AddCartItemRequest) error {
	if userID <= 0 {
		return utils.ErrBadRequest("Invalid user ID")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.ErrBadRequest(err.Error())
	}

	stock, err := s.repo.GetProductStock(req.ProductID)
	if err != nil {
		return err
	}

	if stock <= 0 {
		return utils.ErrBadRequest("Product is out of stock")
	}

	if req.Quantity > stock {
		return utils.ErrBadRequest("Requested quantity exceeds available stock")
	}

	return s.repo.AddItemToCart(userID, req)
}

func (s *CartService) GetCart(userID int) (models.CartResponse, error) {
	if userID <= 0 {
		return models.CartResponse{}, utils.ErrBadRequest("Invalid user ID")
	}

	return s.repo.GetCart(userID)
}

func (s *CartService) RemoveItemFromCart(userID int, itemID int) error {
	if userID <= 0 {
		return utils.ErrBadRequest("Invalid user ID")
	}

	if itemID <= 0 {
		return utils.ErrBadRequest("Invalid cart item ID")
	}

	return s.repo.RemoveItemFromCart(userID, itemID)
}
