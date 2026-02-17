package handlers

import (
	"net/http"
	"sno-webapp/internal/models"

	"github.com/gin-gonic/gin"
)

// ListNews — обработчик для получения списка новостей
func (h *HandlerManager) ListNews(c *gin.Context) {
	// Получаем все новости с помощью сервиса
	newsList, err := h.newsService.GetAllNews(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}) // В случае ошибки возвращаем 500
		return
	}

	// Отправляем список новостей в формате JSON
	c.JSON(http.StatusOK, newsList)
}

// CreateNews — обработчик для создания новой новости
func (h *HandlerManager) CreateNews(c *gin.Context) {
	var newNews models.News
	// Биндим данные из тела запроса в структуру новостей
	if err := c.ShouldBindJSON(&newNews); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	// Создаем новость с помощью сервиса
	err := h.newsService.CreateNews(c.Request.Context(), newNews)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}) // В случае ошибки возвращаем 500
		return
	}

	// Успешный ответ
	c.JSON(http.StatusCreated, gin.H{"message": "news created successfully"})
}
