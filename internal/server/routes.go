package server

import (
	"net/http"
	"os"
	"strings"

	db "sno-webapp/internal/db/postgres"
	"sno-webapp/internal/handlers"
	"sno-webapp/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	// CORS
	allowed := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
	if len(allowed) == 0 || allowed[0] == "" {
		allowed = []string{"http://localhost:5173", "https://snoapp.ru", "https://separated-buf-mix-insulation.trycloudflare.com", "http://localhost:8080", "https://95.174.93.104:3000"} // cloudflared заменить
	}
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowed,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Создание сервисов для работы с данными
	productRepo := db.NewPostgresProductRepository(s.db) // Репозиторий для работы с продуктами
	orderRepo := db.NewPostgresOrderRepository(s.db)     // Репозиторий для заказов
	studentRepo := db.NewPostgresStudentRepository(s.db) // Репозиторий для студентов
	newsRepo := db.NewPostgresNewsRepository(s.db)

	productService := service.NewProductService(productRepo)
	orderService := service.NewShopService(orderRepo)
	studentService := service.NewStudentService(studentRepo)
	newsService := service.NewNewsService(newsRepo)

	// Создание обработчиков
	h := handlers.NewHandlerManager(newsService, studentService, productService, orderService)

	api := r.Group("/api")
	{
		// api.GET("/health", h.Health)
		api.GET("/auth", h.AuthHandler) // ?initData=...

		// students
		api.POST("/students", h.CreateStudent)
		api.GET("/students", h.ListStudents)
		api.GET("/students/:tg_id", h.GetStudentByTgID)
		api.PUT("/students/:tg_id", h.UpdateStudent)
		api.DELETE("/students/:tg_id", h.DeleteStudent)

		// news
		// api.POST("/news", h.CreateNews)
		api.GET("/news", h.ListNews)

		// products
		api.GET("/products", h.ListProducts)

		// leaderboard
		api.GET("/leaderboard", h.Leaderboard)

		// shop
		api.POST("/create-order", h.CreateOrder)
		api.GET("/get-purchased-items", h.GetPurchasedItems)

	}
	return r
}
