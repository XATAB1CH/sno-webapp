package service

import (
	"context"
	db "sno-webapp/internal/db/postgres" // Репозиторий для работы с БД
	"sno-webapp/internal/models"         // Модели данных
)

type OrderService struct {
	repo db.OrderRepository // Репозиторий для работы с заказами
}

// Новый сервис для работы с заказами
func NewShopService(repo db.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// Создание нового заказа
func (ss *OrderService) CreateOrder(ctx context.Context, order *models.Order) error {
	return ss.repo.CreateOrder(ctx, order)
}

func (ss *OrderService) GetOrdersWithProductsByTGID(ctx context.Context, tgID int64) ([]models.OrderWithProduct, error) {
	// Вызов репозитория для получения заказов с данными о товаре
	return ss.repo.GetOrdersWithProductsByTGID(ctx, tgID)
}
