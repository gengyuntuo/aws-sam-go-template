package handler

import (
	"net/http"

	"aws-sam-gin/internal/dto"

	"github.com/gin-gonic/gin"
)

// Root godoc
//
//	@Summary		API 欢迎信息
//	@Description	返回 API 欢迎信息。
//	@Tags			系统
//	@Produce		json
//	@Success		200	{object}	dto.MessageResponse
//	@Router			/ [get]
func Root(c *gin.Context) {
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "hello world"})
}
