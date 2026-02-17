package db

import (
	"context"
	"sno-webapp/internal/models"
)

type NewsRepository interface {
	GetAllNews(ctx context.Context) ([]models.News, error)
	CreateNews(ctx context.Context, newNews models.News) error
}

type PostgresNewsRepository struct {
	*PostgresRepository
}

func NewPostgresNewsRepository(db *PostgresRepository) *PostgresNewsRepository {
	return &PostgresNewsRepository{
		PostgresRepository: db,
	}
}

func (r *PostgresNewsRepository) GetAllNews(ctx context.Context) ([]models.News, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT news_id, title, link, image_url FROM news ORDER BY news_id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var newsList []models.News
	for rows.Next() {
		var news models.News
		if err := rows.Scan(&news.NewsID, &news.Title, &news.Link, &news.ImageURL); err != nil {
			return nil, err
		}
		newsList = append(newsList, news)
	}

	return newsList, nil
}

// TODO: добавление новости
func (r *PostgresNewsRepository) CreateNews(ctx context.Context, newNews models.News) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO news (title, link, image_url) VALUES ($1, $2, $3)`, newNews.Title, newNews.Link, newNews.ImageURL)

	if err != nil {
		return err
	}
	return nil
}

// TODO: удаление новости
// TODO: редактирование новости
