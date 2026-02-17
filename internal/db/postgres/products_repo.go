package db

import (
	"context"
	"sno-webapp/internal/models"
)

// Интерфейс репозитория для работы с продуктами
type ProductRepository interface {
	GetAllProducts(ctx context.Context) ([]models.Product, error)
}

// Репозиторий для работы с PostgreSQL
type PostgresProductRepository struct {
	*PostgresRepository
}

// Конструктор для репозитория
func NewPostgresProductRepository(db *PostgresRepository) *PostgresProductRepository {
	return &PostgresProductRepository{PostgresRepository: db}
}

// Получение всех продуктов
func (r *PostgresProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT product_id, name, price, image_url FROM products ORDER BY product_id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		if err := rows.Scan(&product.ProductID, &product.Name, &product.Price, &product.ImgURL); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, nil
}
