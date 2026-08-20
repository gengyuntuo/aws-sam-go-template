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
	"gorm.io/gorm"
)

func New(db *gorm.DB) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), middleware.Recovery())

	engine.GET("/", handler.Root)
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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
