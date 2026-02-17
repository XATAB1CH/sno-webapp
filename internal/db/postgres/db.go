package db

import (
	"database/sql"
	"fmt"
	"log"
	"sno-webapp/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Абстракция для работы с БД
type PostgresRepository struct {
	db *sql.DB
}

// Конструктор для подключения к базе данных
func New(cfg *config.Config) *PostgresRepository {
	connStr := cfg.GetDbURL()
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}
	return &PostgresRepository{
		db: db,
	}
}

// Возвращаем соединение для простых хендлеров
func (p *PostgresRepository) Conn() *sql.DB {
	return p.db
}

// Закрываем соединение с базой
func (p *PostgresRepository) Close() error {
	fmt.Println("Disconnected from database")
	return p.db.Close()
}
