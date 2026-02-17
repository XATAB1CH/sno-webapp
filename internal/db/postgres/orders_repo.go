package db

import (
	"context"
	"fmt"
	"log"
	"sno-webapp/internal/models"
)

// Интерфейс репозитория для работы с заказами
type OrderRepository interface {
	CreateOrder(ctx context.Context, order *models.Order) error
	GetOrdersWithProductsByTGID(ctx context.Context, tgID int64) ([]models.OrderWithProduct, error)
}

// Репозиторий для работы с PostgreSQL
type PostgresOrderRepository struct {
	*PostgresRepository
}

// Конструктор для репозитория
func NewPostgresOrderRepository(db *PostgresRepository) *PostgresOrderRepository {
	return &PostgresOrderRepository{PostgresRepository: db}
}

// Создание нового заказа
func (r *PostgresOrderRepository) CreateOrder(ctx context.Context, order *models.Order) error {
	// Логируем создание заказа для отладки
	log.Printf("Создание заказа для tg_id: %d, product_id: %d, amount: %.2f", order.TGID, order.ProductID, order.Amount)

	// Обновленный запрос с добавлением tg_id
	_, err := r.db.ExecContext(ctx, `INSERT INTO orders (tg_id, product_id, amount, created_at) VALUES ($1, $2, $3, $4)`,
		order.TGID, order.ProductID, order.Amount, order.CreatedAt)

	// Логируем ошибку, если она есть
	if err != nil {
		log.Printf("Ошибка при создании заказа: %v", err)
	}

	return err
}

// Получение заказов с данными о товаре для tg_id
func (r *PostgresOrderRepository) GetOrdersWithProductsByTGID(ctx context.Context, tgID int64) ([]models.OrderWithProduct, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT 
			o.order_id, 
			o.tg_id, 
			o.product_id, 
			p.name AS product_name, 
			p.price, 
			o.amount, 
			o.created_at
		FROM 
			orders o
		JOIN 
			products p ON o.product_id = p.product_id
		WHERE 
			o.tg_id = $1
	`, tgID)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %v", err)
	}
	defer rows.Close()

	var orders []models.OrderWithProduct
	for rows.Next() {
		var order models.OrderWithProduct
		if err := rows.Scan(&order.OrderID, &order.TGID, &order.ProductID, &order.ProductName, &order.Price, &order.Amount, &order.CreatedAt); err != nil {
			return nil, fmt.Errorf("ошибка сканирования данных: %v", err)
		}
		orders = append(orders, order)
	}

	return orders, nil
}
