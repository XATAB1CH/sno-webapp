package models

import "time"

// Order — структура для заказа
type Order struct {
	OrderID   int64     `json:"order_id"`   // ID заказа
	TGID      int64     `json:"tg_id"`      // ID пользователя (Telegram)
	ProductID int64     `json:"product_id"` // ID товара
	Amount    float64   `json:"amount"`     // Сумма заказа
	CreatedAt time.Time `json:"created_at"` // Дата создания
}

// OrderWithProduct — структура для заказа с данными о товаре
type OrderWithProduct struct {
	OrderID     int64     `json:"order_id"`
	TGID        int64     `json:"tg_id"`
	ProductID   int64     `json:"product_id"`
	ProductName string    `json:"product_name"`
	Price       float64   `json:"price"`
	Amount      float64   `json:"amount"`
	CreatedAt   time.Time `json:"created_at"`
}

func CreateOrder(tgID, productID int64, amount float64) *Order {
	return &Order{
		TGID:      tgID,
		ProductID: productID,
		Amount:    amount,
		CreatedAt: time.Now(),
	}
}
