package service

import (
	"context"
	db "sno-webapp/internal/db/postgres" // Репозиторий для работы с БД
	"sno-webapp/internal/models"         // Модели данных
)

type ProductService struct {
	repo db.ProductRepository // Репозиторий для работы с продуктами
}

// Новый сервис для работы с продуктами
func NewProductService(repo db.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// Получение всех продуктов
func (ps *ProductService) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return ps.repo.GetAllProducts(ctx)
}
