package repository

import (
	"database/sql"

	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/models"
	"github.com/vivekverma328/grocery-store-management-system/utils"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (r *ProductRepository) CreateProduct(product *models.Product) error {
	query := `INSERT INTO products (name, price, stock) VALUES ($1, $2, $3) RETURNING id`
	err := database.DB.QueryRow(query, product.Name, product.Price, product.Stock).Scan(&product.ID)
	if err != nil {
		return utils.ErrInternal("failed to create product")
	}

	return nil
}

func (r *ProductRepository) GetProducts() ([]models.Product, error) {
	rows, err := database.DB.Query(`SELECT id, name, price, stock FROM products ORDER BY id`)
	if err != nil {
		return nil, utils.ErrInternal("failed to fetch products")
	}
	defer rows.Close()

	var products []models.Product

	for rows.Next() {
		var p models.Product

		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, utils.ErrInternal("failed to read product data")
		}

		products = append(products, p)
	}

	if len(products) == 0 {
		return nil, utils.ErrNotFound("no product found")
	}

	return products, nil
}

func (r *ProductRepository) GetProductById(id int) (models.Product, error) {
	var product models.Product

	err := database.DB.QueryRow(
		`SELECT id, name, price, stock FROM products WHERE id=$1`,
		id,
	).Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	if err != nil {
		if err == sql.ErrNoRows {
			return product, utils.ErrNotFound("product not found")
		}

		return product, utils.ErrInternal("failed to fetch product")
	}

	return product, nil
}

func (r *ProductRepository) UpdateProduct(id int, product models.Product) (models.Product, error) {
	result, err := database.DB.Exec(
		`UPDATE products SET name=$1, price=$2, stock=$3 WHERE id=$4`,
		product.Name,
		product.Price,
		product.Stock,
		id,
	)
	if err != nil {
		return models.Product{}, utils.ErrInternal("failed to update product")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Product{}, utils.ErrNotFound("product not found")
	}

	var updated models.Product

	err = database.DB.QueryRow(
		`SELECT id, name, price, stock FROM products WHERE id=$1`,
		id,
	).Scan(&updated.ID, &updated.Name, &updated.Price, &updated.Stock)

	if err != nil {
		return models.Product{}, utils.ErrInternal("failed to fetch updated product")
	}

	return updated, nil
}

func (r *ProductRepository) DeleteProduct(id int) error {
	result, err := database.DB.Exec(
		`DELETE FROM products WHERE id=$1`,
		id,
	)
	if err != nil {
		return utils.ErrInternal("failed to delete product")
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return utils.ErrNotFound("product not found")
	}

	return nil
}
