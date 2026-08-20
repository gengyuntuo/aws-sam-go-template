package middleware

import (
	"net/http"
	"runtime/debug"

	"aws-sam-gin/internal/dto"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const InternalErrorCode = 1

func Recovery(logger *zap.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = zap.NewNop()
	}

	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logger.Error("panic recovered",
			zap.Any("panic", recovered),
			zap.ByteString("stack", debug.Stack()),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)

		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			dto.NewErrorResponse(InternalErrorCode, "internal server error"),
		)
	})
}
