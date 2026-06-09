package repository

import (
	"database/sql"

	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type AuthRepository struct{}

func NewAuthRepository() *AuthRepository {
	return &AuthRepository{}
}

func (r *AuthRepository) CreateAuthUser(user *models.AuthUser) error {
	query := `
		INSERT INTO auth_users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, role
	`

	err := database.DB.QueryRow(
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID, &user.Role)

	if err != nil {
		return utils.ErrInternal("failed to create user")
	}

	return nil
}

func (r *AuthRepository) GetAuthUserByEmail(email string) (models.AuthUser, error) {
	var user models.AuthUser

	query := `
		SELECT id, name, email, password_hash, role
		FROM auth_users
		WHERE email = $1
	`

	err := database.DB.QueryRow(query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return user, utils.ErrNotFound("user not found")
		}

		return user, utils.ErrInternal("failed to fetch user")
	}

	return user, nil
}
