package routes

import (
	"apibox_server/handlers"
	v1 "apibox_server/handlers/v1"
	v2 "apibox_server/handlers/v2"
	"apibox_server/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(r *gin.Engine) {
	// 添加中间件
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())

	// 健康检查端点
	r.GET("/health", handlers.HealthCheck)

	// 根路径
	r.GET("/", handlers.RootHandler)

	// API v1 路由组
	v1Group := r.Group("/api/v1")
	{
		v1Group.GET("/info", v1.GetInfo)
		v1Group.GET("/users", v1.GetUsers)
		v1Group.GET("/users/:id", v1.GetUserByID)
		v1Group.POST("/users", v1.CreateUser)
		v1Group.PUT("/users/:id", v1.UpdateUser)
		v1Group.DELETE("/users/:id", v1.DeleteUser)
	}

	// API v2 路由组
	v2Group := r.Group("/api/v2")
	{
		v2Group.GET("/info", v2.GetInfo)
		v2Group.GET("/products", v2.GetProducts)
		v2Group.GET("/products/:id", v2.GetProductByID)
	}

	// 测试端点 - 用于测试不同的 HTTP 方法
	r.Any("/test/*path", handlers.TestHandler)
}
