package service

import (
	"context"
	db "sno-webapp/internal/db/postgres"
	"sno-webapp/internal/models"
)

type NewsService struct {
	repo db.NewsRepository
}

func NewNewsService(repo db.NewsRepository) *NewsService {
	return &NewsService{repo: repo}
}

func (s *NewsService) GetAllNews(ctx context.Context) ([]models.News, error) {
	return s.repo.GetAllNews(ctx)
}

func (s *NewsService) CreateNews(ctx context.Context, newNews models.News) error {
	return s.repo.CreateNews(ctx, newNews)
}
