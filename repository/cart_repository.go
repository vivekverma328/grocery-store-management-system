package repository

import (
	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type CartRepository struct{}

func NewCartRepository() *CartRepository {
	return &CartRepository{}
}

func (r *CartRepository) GetOrCreateCart(userID int) (int, error) {
	var cartID int

	err := database.DB.QueryRow(
		`SELECT id FROM carts WHERE user_id=$1`,
		userID,
	).Scan(&cartID)

	if err == nil {
		return cartID, nil
	}

	err = database.DB.QueryRow(
		`INSERT INTO carts (user_id) VALUES ($1) RETURNING id`,
		userID,
	).Scan(&cartID)

	if err != nil {
		return 0, utils.ErrInternal("failed to create cart")
	}

	return cartID, nil
}

func (r *CartRepository) AddItemToCart(userID int, req models.AddCartItemRequest) error {
	cartID, err := r.GetOrCreateCart(userID)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO cart_items (cart_id, product_id, quantity)
		VALUES ($1, $2, $3)
	`

	_, err = database.DB.Exec(query, cartID, req.ProductID, req.Quantity)
	if err != nil {
		return utils.ErrInternal("failed to add item to cart")
	}

	return nil
}

func (r *CartRepository) GetCart(userID int) (models.CartResponse, error) {
	cartID, err := r.GetOrCreateCart(userID)
	if err != nil {
		return models.CartResponse{}, err
	}

	query := `
		SELECT 
			ci.id,
			p.id,
			p.name,
			p.price,
			ci.quantity,
			(p.price * ci.quantity) AS subtotal
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = $1
		ORDER BY ci.id
	`

	rows, err := database.DB.Query(query, cartID)
	if err != nil {
		return models.CartResponse{}, utils.ErrInternal("failed to fetch cart")
	}
	defer rows.Close()

	var cart models.CartResponse
	var total float64

	for rows.Next() {
		var item models.CartItem

		err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Name,
			&item.Price,
			&item.Quantity,
			&item.Subtotal,
		)
		if err != nil {
			return models.CartResponse{}, utils.ErrInternal("failed to read cart item")
		}

		total += item.Subtotal
		cart.Items = append(cart.Items, item)
	}

	cart.Total = total

	return cart, nil
}

func (r *CartRepository) RemoveItemFromCart(userID int, itemID int) error {
	cartID, err := r.GetOrCreateCart(userID)
	if err != nil {
		return err
	}

	result, err := database.DB.Exec(
		`DELETE FROM cart_items WHERE id=$1 AND cart_id=$2`,
		itemID,
		cartID,
	)
	if err != nil {
		return utils.ErrInternal("failed to remove cart item")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return utils.ErrNotFound("cart item not found")
	}

	return nil
}

func (r *CartRepository) GetProductStock(productID int) (int, error) {
	var stock int

	err := database.DB.QueryRow(
		`SELECT stock FROM products WHERE id=$1`,
		productID,
	).Scan(&stock)

	if err != nil {
		return 0, utils.ErrNotFound("product not found")
	}

	return stock, nil
}
