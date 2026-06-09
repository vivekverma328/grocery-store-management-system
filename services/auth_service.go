package services

import (
	"time"

	"github.com/vivekverma328/grocery-store-management-system/config"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository interface {
	CreateAuthUser(user *models.AuthUser) error
	GetAuthUserByEmail(email string) (models.AuthUser, error)
}

type AuthService struct {
	repo AuthRepository
}

func NewAuthService(repo AuthRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

var jwtSecret = []byte(config.GetEnv("JWT_SECRET"))

func (s *AuthService) Signup(req models.SignupRequest) (models.AuthUser, error) {
	if err := utils.ValidateStruct(req); err != nil {
		return models.AuthUser{}, utils.ErrBadRequest(err.Error())
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.AuthUser{}, utils.ErrInternal("failed to hash password")
	}

	user := models.AuthUser{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	if err := s.repo.CreateAuthUser(&user); err != nil {
		return models.AuthUser{}, err
	}

	return user, nil
}

func (s *AuthService) Login(req models.LoginRequest) (map[string]string, error) {
	if err := utils.ValidateStruct(req); err != nil {
		return nil, utils.ErrBadRequest(err.Error())
	}

	user, err := s.repo.GetAuthUserByEmail(req.Email)
	if err != nil {
		return nil, utils.ErrBadRequest("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, utils.ErrBadRequest("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return nil, utils.ErrInternal("failed to generate token")
	}

	return map[string]string{
		"token": tokenString,
		"role":  user.Role,
	}, nil
}
