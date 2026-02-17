package handlers

import (
	"net/http"
	"strconv"
	"time"

	"sno-webapp/internal/models"

	"github.com/gin-gonic/gin"
)

// CreateOrder — обработчик для создания заказа
func (h *HandlerManager) CreateOrder(c *gin.Context) {
	var orderRequest struct {
		ProductID int64   `json:"product_id"` // ID товара
		Amount    float64 `json:"amount"`     // Сумма
	}

	// Биндим данные из тела запроса
	if err := c.ShouldBindJSON(&orderRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	// Извлекаем tg_id из заголовка запроса
	tgIDstr := c.GetHeader("tg-id")
	if tgIDstr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
		return
	}

	tgID, _ := strconv.Atoi(tgIDstr)

	// Получаем пользователя из БД по tg_id
	student, err := h.studentsService.GetStudentByTGID(c.Request.Context(), int64(tgID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить данные пользователя"})
		return
	}

	// Проверяем, достаточно ли средств на балансе
	if student.Balance < orderRequest.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "недостаточно средств"})
		return
	}

	// Списываем средства с баланса
	newBalance := student.Balance - orderRequest.Amount
	err = h.studentsService.UpdateStudentBalance(c.Request.Context(), int64(tgID), newBalance)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось обновить баланс"})
		return
	}

	// Создаем запись о заказе
	order := models.Order{
		TGID:      int64(tgID),
		ProductID: orderRequest.ProductID,
		Amount:    orderRequest.Amount,
		CreatedAt: time.Now(), // Получаем текущее время
	}

	// Сохраняем заказ в БД
	err = h.orderService.CreateOrder(c.Request.Context(), &order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
		return
	}

	// Успешный ответ
	c.JSON(http.StatusOK, gin.H{
		"message":     "покупка успешно совершена",
		"new_balance": newBalance,
		"product_id":  orderRequest.ProductID, // ID товара
		"amount":      orderRequest.Amount,    // Сумма
		"order_id":    order.OrderID,          // Возвращаем ID заказа
	})
}

// GetPurchasedItems — обработчик для получения купленных товаров
func (h *HandlerManager) GetPurchasedItems(c *gin.Context) {
	// Извлекаем tg_id из заголовка запроса
	tgIDstr := c.GetHeader("tg-id")
	if tgIDstr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
		return
	}

	tgID, _ := strconv.Atoi(tgIDstr)

	// Получаем список заказов пользователя по tg_id
	orders, err := h.orderService.GetOrdersWithProductsByTGID(c.Request.Context(), int64(tgID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить заказы"})
		return
	}

	// Преобразуем заказы в формат, который можно отдать клиенту
	purchasedItems := make([]gin.H, len(orders))
	for i, order := range orders {
		purchasedItems[i] = gin.H{
			"product_name": order.ProductName, // Здесь предполагается, что мы добавляем название товара
			"created_at":   order.CreatedAt,   // Время покупки
		}
	}

	// Отправляем успешный ответ с данными
	c.JSON(http.StatusOK, purchasedItems)
}
