package handlers

import "github.com/gin-gonic/gin"

func (h *HandlerManager) ListProducts(c *gin.Context) {
	products, err := h.productsService.GetAllProducts(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, products)
}
