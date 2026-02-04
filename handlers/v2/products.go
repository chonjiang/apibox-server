package v2

import (
	"fmt"
	"net/http"

	"apibox_server/models"

	"github.com/gin-gonic/gin"
)

// GetProducts 获取产品列表
func GetProducts(c *gin.Context) {
	products := []models.Product{
		{ID: 1, Name: "产品A", Price: 99.99},
		{ID: 2, Name: "产品B", Price: 199.99},
		{ID: 3, Name: "产品C", Price: 299.99},
	}

	response := models.SuccessResponse("获取产品列表成功", map[string]interface{}{
		"products": products,
		"total":    len(products),
	})
	c.JSON(http.StatusOK, response)
}

// GetProductByID 根据 ID 获取产品
func GetProductByID(c *gin.Context) {
	id := c.Param("id")
	response := models.SuccessResponse(
		fmt.Sprintf("获取产品 %s 成功", id),
		map[string]interface{}{
			"id":    id,
			"name":  "产品" + id,
			"price": 99.99,
		},
	)
	c.JSON(http.StatusOK, response)
}
