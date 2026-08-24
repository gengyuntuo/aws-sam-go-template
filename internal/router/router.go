package router

import (
	_ "aws-sam-gin/docs"
	"aws-sam-gin/internal/cache"
	"aws-sam-gin/internal/handler"
	"aws-sam-gin/internal/middleware"
	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func New(
	db *gorm.DB,
	redisClient *redis.Client,
	smsSender service.SmsSendService,
	enableSwaggerUI bool,
	logger *zap.Logger,
) *gin.Engine {
	engine := gin.New()
	engine.Use(middleware.RequestLogger(logger), middleware.Recovery(logger))

	engine.GET("/", handler.Root)
	if enableSwaggerUI {
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	health := handler.NewHealth(db)
	users := handler.NewUser(service.NewUser(repository.NewUser(db)))
	platformAccounts := handler.NewSmsPlatformAccount(service.NewSmsPlatformAccount(repository.NewSmsPlatformAccount(db)))
	templateConfigs := handler.NewSmsTemplateConfig(service.NewSmsTemplateConfig(repository.NewSmsTemplateConfig(db)))
	smsCallbacks := handler.NewSmsCallback(service.NewSmsCallback(logger))
	smsSend := handler.NewSmsSend(smsSender)
	smsAuthentication := middleware.SmsAuthentication(
		repository.NewSmsAuthentication(db),
		cache.NewSmsNonceStore(redisClient),
		logger,
	)
	api := engine.Group("/api/v1")
	api.GET("/health", health.Check)
	api.POST("/users", users.Create)
	api.GET("/users", users.List)
	api.GET("/users/:id", users.Get)
	api.PUT("/users/:id", users.Update)
	api.DELETE("/users/:id", users.Delete)

	api.POST("/sms/platform-accounts", platformAccounts.Create)
	api.GET("/sms/platform-accounts", platformAccounts.List)
	api.GET("/sms/platform-accounts/:id", platformAccounts.Get)
	api.PUT("/sms/platform-accounts/:id", platformAccounts.Update)
	api.DELETE("/sms/platform-accounts/:id", platformAccounts.Delete)

	api.POST("/sms/template-configs", templateConfigs.Create)
	api.GET("/sms/template-configs", templateConfigs.List)
	api.GET("/sms/template-configs/:id", templateConfigs.Get)
	api.PUT("/sms/template-configs/:id", templateConfigs.Update)
	api.DELETE("/sms/template-configs/:id", templateConfigs.Delete)

	authenticatedSMS := api.Group("/sms")
	authenticatedSMS.Use(smsAuthentication)
	authenticatedSMS.POST("/messages/batch", smsSend.Batch)
	authenticatedSMS.POST("/messages/personalized", smsSend.Personalized)
	authenticatedSMS.POST("/verification-codes", smsSend.SendVerificationCode)
	authenticatedSMS.POST("/verification-codes/verify", smsSend.VerifyCode)

	// The SMS platform may push uplink messages and delivery reports to a shared
	// URL (dispatched on msgtype) or to the two dedicated URLs below.
	api.GET("/sms/callback", smsCallbacks.Receive)
	api.POST("/sms/callback", smsCallbacks.Receive)
	api.GET("/sms/callback/uplink", smsCallbacks.Uplink)
	api.POST("/sms/callback/uplink", smsCallbacks.Uplink)
	api.GET("/sms/callback/report", smsCallbacks.DeliveryReport)
	api.POST("/sms/callback/report", smsCallbacks.DeliveryReport)

	return engine
}
