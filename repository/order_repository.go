package repository

import (
	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type OrderRepository struct{}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

func (r *OrderRepository) PlaceOrder(userID int) (models.Order, error) {
	tx, err := database.DB.Begin()
	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to start transaction")
	}

	defer tx.Rollback()

	var cartID int

	err = tx.QueryRow(
		`SELECT id FROM carts WHERE user_id=$1`,
		userID,
	).Scan(&cartID)

	if err != nil {
		return models.Order{}, utils.ErrBadRequest("cart not found")
	}

	rows, err := tx.Query(`
		SELECT 
			ci.product_id,
			p.name,
			p.price,
			p.stock,
			ci.quantity
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = $1
	`, cartID)

	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to fetch cart items")
	}
	defer rows.Close()

	type itemData struct {
		ProductID int
		Name      string
		Price     float64
		Stock     int
		Quantity  int
	}

	var items []itemData
	var total float64

	for rows.Next() {
		var item itemData

		err := rows.Scan(
			&item.ProductID,
			&item.Name,
			&item.Price,
			&item.Stock,
			&item.Quantity,
		)

		if err != nil {
			return models.Order{}, utils.ErrInternal("failed to read cart items")
		}

		if item.Quantity > item.Stock {
			return models.Order{}, utils.ErrBadRequest(item.Name + " does not have enough stock")
		}

		total += item.Price * float64(item.Quantity)

		items = append(items, item)
	}

	if len(items) == 0 {
		return models.Order{}, utils.ErrBadRequest("cart is empty")
	}

	var order models.Order

	err = tx.QueryRow(`
		INSERT INTO orders (user_id, total_amount)
		VALUES ($1, $2)
		RETURNING id, user_id, total_amount, status, created_at
	`,
		userID,
		total,
	).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalAmount,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to create order")
	}

	for _, item := range items {

		_, err := tx.Exec(`
			INSERT INTO order_items (
				order_id,
				product_id,
				quantity,
				price_at_purchase
			)
			VALUES ($1, $2, $3, $4)
		`,
			order.ID,
			item.ProductID,
			item.Quantity,
			item.Price,
		)

		if err != nil {
			return models.Order{}, utils.ErrInternal("failed to create order items")
		}

		_, err = tx.Exec(`
			UPDATE products
			SET stock = stock - $1
			WHERE id = $2
		`,
			item.Quantity,
			item.ProductID,
		)

		if err != nil {
			return models.Order{}, utils.ErrInternal("failed to update stock")
		}

		order.Items = append(order.Items, models.OrderItem{
			ProductID:       item.ProductID,
			Name:            item.Name,
			Quantity:        item.Quantity,
			PriceAtPurchase: item.Price,
			Subtotal:        item.Price * float64(item.Quantity),
		})
	}

	_, err = tx.Exec(
		`DELETE FROM cart_items WHERE cart_id=$1`,
		cartID,
	)

	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to clear cart")
	}

	err = tx.Commit()
	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to commit order")
	}

	return order, nil
}

func (r *OrderRepository) GetOrdersByUserID(userID int) ([]models.Order, error) {
	rows, err := database.DB.Query(`
		SELECT id, user_id, total_amount, status, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)

	if err != nil {
		return nil, utils.ErrInternal("failed to fetch orders")
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var order models.Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalAmount,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			return nil, utils.ErrInternal("failed to read order")
		}

		items, err := r.GetOrderItems(order.ID)
		if err != nil {
			return nil, err
		}

		order.Items = items
		orders = append(orders, order)
	}

	return orders, nil
}

func (r *OrderRepository) GetOrderItems(orderID int) ([]models.OrderItem, error) {
	rows, err := database.DB.Query(`
		SELECT 
			oi.id,
			oi.product_id,
			p.name,
			oi.quantity,
			oi.price_at_purchase,
			(oi.quantity * oi.price_at_purchase) AS subtotal
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = $1
		ORDER BY oi.id
	`, orderID)

	if err != nil {
		return nil, utils.ErrInternal("failed to fetch order items")
	}
	defer rows.Close()

	var items []models.OrderItem

	for rows.Next() {
		var item models.OrderItem

		err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Name,
			&item.Quantity,
			&item.PriceAtPurchase,
			&item.Subtotal,
		)

		if err != nil {
			return nil, utils.ErrInternal("failed to read order item")
		}

		items = append(items, item)
	}

	return items, nil
}

func (r *OrderRepository) GetAllOrders() ([]models.Order, error) {
	rows, err := database.DB.Query(`
		SELECT id, user_id, total_amount, status, created_at
		FROM orders
		ORDER BY created_at DESC
	`)

	if err != nil {
		return nil, utils.ErrInternal("failed to fetch orders")
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var order models.Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalAmount,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			return nil, utils.ErrInternal("failed to read order")
		}

		items, err := r.GetOrderItems(order.ID)
		if err != nil {
			return nil, err
		}

		order.Items = items
		orders = append(orders, order)
	}

	return orders, nil
}

func (r *OrderRepository) UpdateOrderStatus(orderID int, status string) (models.Order, error) {
	result, err := database.DB.Exec(`
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`, status, orderID)

	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to update order status")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Order{}, utils.ErrNotFound("order not found")
	}

	var order models.Order

	err = database.DB.QueryRow(`
		SELECT id, user_id, total_amount, status, created_at
		FROM orders
		WHERE id = $1
	`, orderID).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalAmount,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		return models.Order{}, utils.ErrInternal("failed to fetch updated order")
	}

	items, err := r.GetOrderItems(order.ID)
	if err != nil {
		return models.Order{}, err
	}

	order.Items = items

	return order, nil
}
