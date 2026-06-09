package services

import (
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type ProductRepository interface {
	CreateProduct(product *models.Product) error
	GetProducts() ([]models.Product, error)
	GetProductById(id int) (models.Product, error)
	UpdateProduct(id int, product models.Product) (models.Product, error)
	DeleteProduct(id int) error
}

type ProductService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

func (s *ProductService) CreateProduct(product *models.Product) error {
	if product == nil {
		return utils.ErrBadRequest("Product payload is required")
	}

	if err := utils.ValidateStruct(*product); err != nil {
		return utils.ErrBadRequest(err.Error())
	}

	return s.repo.CreateProduct(product)
}

func (s *ProductService) GetProducts() ([]models.Product, error) {
	return s.repo.GetProducts()
}

func (s *ProductService) GetProductById(id int) (models.Product, error) {
	if id <= 0 {
		return models.Product{}, utils.ErrBadRequest("Invalid product ID")
	}

	return s.repo.GetProductById(id)
}

func (s *ProductService) UpdateProduct(id int, product models.Product) (models.Product, error) {
	if id <= 0 {
		return models.Product{}, utils.ErrBadRequest("Invalid product ID")
	}

	if err := utils.ValidateStruct(product); err != nil {
		return models.Product{}, utils.ErrBadRequest(err.Error())
	}

	return s.repo.UpdateProduct(id, product)
}

func (s *ProductService) DeleteProduct(id int) error {
	if id <= 0 {
		return utils.ErrBadRequest("Invalid product ID")
	}

	return s.repo.DeleteProduct(id)
}
