package handler

import (
	"net/http"

	"aws-sam-gin/internal/dto"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Health struct {
	db *gorm.DB
}

func NewHealth(db *gorm.DB) *Health {
	return &Health{db: db}
}

// Check godoc
//
//	@Summary		健康检查
//	@Description	检查 API 及已配置数据库的健康状态。
//	@Tags			系统
//	@Produce		json
//	@Success		200	{object}	dto.HealthResponse
//	@Failure		503	{object}	dto.HealthResponse
//	@Router			/api/v1/health [get]
func (h *Health) Check(c *gin.Context) {
	response := dto.HealthResponse{Status: "ok"}

	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
			c.JSON(http.StatusServiceUnavailable, dto.HealthResponse{Status: "unavailable"})
			return
		}
		response.Database = "connected"
	}

	c.JSON(http.StatusOK, response)
}
