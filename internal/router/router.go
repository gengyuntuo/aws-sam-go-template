package router

import (
	_ "aws-sam-gin/docs"
	"aws-sam-gin/internal/handler"
	"aws-sam-gin/internal/middleware"
	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func New(db *gorm.DB, enableSwaggerUI bool, logger *zap.Logger) *gin.Engine {
	engine := gin.New()
	engine.Use(middleware.RequestLogger(logger), middleware.Recovery(logger))

	engine.GET("/", handler.Root)
	if enableSwaggerUI {
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	health := handler.NewHealth(db)
	users := handler.NewUser(service.NewUser(repository.NewUser(db)))
	api := engine.Group("/api/v1")
	api.GET("/health", health.Check)
	api.POST("/users", users.Create)
	api.GET("/users", users.List)
	api.GET("/users/:id", users.Get)
	api.PUT("/users/:id", users.Update)
	api.DELETE("/users/:id", users.Delete)

	return engine
}
