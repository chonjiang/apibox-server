package main

import (
	"log"

	"apibox_server/config"
	"apibox_server/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 设置 Gin 模式
	gin.SetMode(cfg.Mode)

	// 创建 Gin 路由
	r := gin.Default()

	// 设置路由
	routes.SetupRoutes(r)

	// 启动服务器
	log.Printf("🚀 API 服务启动在端口 %s", cfg.Port)
	log.Printf("📝 健康检查: http://localhost:%s/health", cfg.Port)
	log.Printf("📝 API 信息: http://localhost:%s/api/v1/info", cfg.Port)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
