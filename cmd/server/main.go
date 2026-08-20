package main

import (
	"log"

	"aws-sam-gin/internal/app"
	"aws-sam-gin/internal/config"
)

// @title AWS SAM Gin API
// @version 1.0
// @description Gin、GORM 和 MySQL 用户管理 API。
// @BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	if err := app.Run(cfg); err != nil {
		log.Fatalf("run application: %v", err)
	}
}
