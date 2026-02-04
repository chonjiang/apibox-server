package v1

import (
	"net/http"

	"apibox_server/models"

	"github.com/gin-gonic/gin"
)

// GetInfo 获取服务信息
func GetInfo(c *gin.Context) {
	response := models.SuccessResponse("API v1 信息", map[string]interface{}{
		"version": "v1",
		"path":    c.Request.URL.Path,
		"method":  c.Request.Method,
		"headers": c.Request.Header,
		"host":    c.Request.Host,
		"remote":  c.ClientIP(),
	})
	c.JSON(http.StatusOK, response)
}
