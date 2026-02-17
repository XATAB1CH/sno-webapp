package handlers

import (
	"sno-webapp/internal/service"
)

type HandlerManager struct {
	newsService     *service.NewsService
	studentsService *service.StudentService
	productsService *service.ProductService
	orderService    *service.OrderService
}

func NewHandlerManager(newsService *service.NewsService, studentService *service.StudentService, productService *service.ProductService, orderService *service.OrderService) *HandlerManager {
	return &HandlerManager{
		newsService:     newsService,
		studentsService: studentService,
		productsService: productService,
		orderService:    orderService,
	}
}
