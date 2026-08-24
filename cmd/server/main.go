package main

import (
	"log"

	"aws-sam-gin/internal/app"
	"aws-sam-gin/internal/config"
	"aws-sam-gin/internal/logging"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// @title			AWS SAM Gin API
// @version		1.0
// @description	Gin、GORM 和 PostgreSQL 用户管理 API。
// @BasePath		/
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	mode := logging.ResolveMode(cfg.Server.GinMode)
	gin.SetMode(mode)

	logger, err := logging.New(mode)
	if err != nil {
		log.Fatalf("build logger: %v", err)
	}
	defer logging.Sync(logger)

	if err := app.Run(cfg, logger); err != nil {
		logger.Fatal("run application", zap.Error(err))
	}
}
