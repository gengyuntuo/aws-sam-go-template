package middleware

import (
	"net/http"

	"aws-sam-gin/internal/dto"
	"github.com/gin-gonic/gin"
)

const InternalErrorCode = 1

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			dto.NewErrorResponse(InternalErrorCode, "abc"),
		)
	})
}
