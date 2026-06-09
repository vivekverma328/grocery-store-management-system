package services

import (
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type UserRepository interface {
	CreateUser(user *models.User) error
	GetUsers() ([]models.User, error)
	GetUserById(id int) (models.User, error)
	UpdateUser(id int, user models.User) (models.User, error)
	DeleteUser(id int) error
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(user *models.User) error {
	if user == nil {
		return utils.ErrBadRequest("User payload is required")
	}

	if err := utils.ValidateStruct(*user); err != nil {
		return utils.ErrBadRequest(err.Error())
	}

	return s.repo.CreateUser(user)
}

func (s *UserService) GetUsers() ([]models.User, error) {
	return s.repo.GetUsers()
}

func (s *UserService) GetUserById(id int) (models.User, error) {
	if id <= 0 {
		return models.User{}, utils.ErrBadRequest("Invalid user ID")
	}

	return s.repo.GetUserById(id)
}

func (s *UserService) UpdateUser(id int, user models.User) (models.User, error) {
	if id <= 0 {
		return models.User{}, utils.ErrBadRequest("Invalid user ID")
	}

	if err := utils.ValidateStruct(user); err != nil {
		return models.User{}, utils.ErrBadRequest(err.Error())
	}

	return s.repo.UpdateUser(id, user)
}

func (s *UserService) DeleteUser(id int) error {
	if id <= 0 {
		return utils.ErrBadRequest("Invalid user ID")
	}

	return s.repo.DeleteUser(id)
}
