package config

import (
	"os"
)

// Config 应用配置
type Config struct {
	Port string
	Mode string
}

// Load 加载配置
func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mode := os.Getenv("GIN_MODE")
	if mode == "" {
		mode = "release"
	}

	return &Config{
		Port: port,
		Mode: mode,
	}
}
