package server

import (
	"fmt"
	"net/http"
	"time"

	"sno-webapp/internal/config"
	db "sno-webapp/internal/db/postgres"

	_ "github.com/joho/godotenv/autoload"
)

type Server struct {
	db  *db.PostgresRepository
	cfg *config.Config
}

func NewServer(cfg *config.Config) *http.Server {
	NewServer := &Server{
		db:  db.New(cfg),
		cfg: cfg,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", NewServer.cfg.GetServerPort()),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}

// func (s *Server) StartHTTPS() error {
// 	// Путь к сертификату и приватному ключу
// 	certFile := "../../ssl_keys/cert.pem" // Путь к вашему сертификату
// 	keyFile := "../../ssl_keys/key.pem"   // Путь к вашему приватному ключу

// 	// Запуск HTTPS-сервера
// 	fmt.Printf("Starting HTTPS server on port %d...\n", s.cfg.GetServerPort())
// 	return http.ListenAndServeTLS(fmt.Sprintf(":%d", s.cfg.GetServerPort()), certFile, keyFile, s.RegisterRoutes())
// }
