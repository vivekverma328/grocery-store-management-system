package repository

import (
	"database/sql"

	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) CreateUser(user *models.User) error {
	query := `INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id`
	err := database.DB.QueryRow(query, user.Name, user.Age).Scan(&user.ID)
	if err != nil {
		return utils.ErrInternal("failed to create user")
	}
	return nil
}

func (r *UserRepository) GetUsers() ([]models.User, error) {
	rows, err := database.DB.Query(`SELECT id, name, age FROM users ORDER BY id`)
	if err != nil {
		return nil, utils.ErrInternal("failed to fetch users")
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Age); err != nil {
			return nil, utils.ErrInternal("failed to read user data")
		}
		users = append(users, u)
	}

	if len(users) == 0 {
		return nil, utils.ErrNotFound("no user found")
	}

	return users, nil
}

func (r *UserRepository) GetUserById(id int) (models.User, error) {
	var user models.User

	err := database.DB.QueryRow(
		`SELECT id, name, age FROM users WHERE id=$1`,
		id,
	).Scan(&user.ID, &user.Name, &user.Age)

	if err != nil {
		if err == sql.ErrNoRows {
			return user, utils.ErrNotFound("user not found")
		}
		return user, utils.ErrInternal("failed to fetch user")
	}

	return user, nil
}

func (r *UserRepository) UpdateUser(id int, user models.User) (models.User, error) {
	result, err := database.DB.Exec(
		`UPDATE users SET name=$1, age=$2 WHERE id=$3`,
		user.Name,
		user.Age,
		id,
	)
	if err != nil {
		return models.User{}, utils.ErrInternal("failed to update user")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.User{}, utils.ErrNotFound("user not found")
	}

	var updated models.User
	err = database.DB.QueryRow(
		`SELECT id, name, age FROM users WHERE id=$1`,
		id,
	).Scan(&updated.ID, &updated.Name, &updated.Age)

	if err != nil {
		return models.User{}, utils.ErrInternal("failed to fetch updated user")
	}

	return updated, nil
}

func (r *UserRepository) DeleteUser(id int) error {
	result, err := database.DB.Exec(
		`DELETE FROM users WHERE id=$1`,
		id,
	)
	if err != nil {
		return utils.ErrInternal("failed to delete user")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return utils.ErrNotFound("user not found")
	}

	return nil
}
