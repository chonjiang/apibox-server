package handlers

import (
	"net/http"

	"apibox_server/models"

	"github.com/gin-gonic/gin"
)

// HealthCheck 健康检查
func HealthCheck(c *gin.Context) {
	response := models.SuccessResponse("服务运行正常", map[string]interface{}{
		"status":  "healthy",
		"service": "apibox_server",
	})
	c.JSON(http.StatusOK, response)
}

// RootHandler 根路径处理器
func RootHandler(c *gin.Context) {
	response := models.SuccessResponse("欢迎使用 API Box Server", map[string]interface{}{
		"service": "apibox_server",
		"version": "1.0.0",
		"endpoints": []string{
			"GET /health",
			"GET /api/v1/info",
			"GET /api/v1/users",
			"GET /api/v1/users/:id",
			"POST /api/v1/users",
			"PUT /api/v1/users/:id",
			"DELETE /api/v1/users/:id",
			"GET /api/v2/info",
			"GET /api/v2/products",
			"GET /api/v2/products/:id",
			"ANY /test/*path",
		},
	})
	c.JSON(http.StatusOK, response)
}

// TestHandler 测试处理器 - 用于测试任意路径和方法
func TestHandler(c *gin.Context) {
	path := c.Param("path")
	response := models.SuccessResponse("测试端点响应", map[string]interface{}{
		"path":        path,
		"full_path":   c.Request.URL.Path,
		"method":      c.Request.Method,
		"query":       c.Request.URL.Query(),
		"headers":     c.Request.Header,
		"host":        c.Request.Host,
		"remote_addr": c.ClientIP(),
		"user_agent":  c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, response)
}
