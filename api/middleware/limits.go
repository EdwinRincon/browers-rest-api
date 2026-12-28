package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/gin-gonic/gin"
)

// maxBodyBytes is far above any JSON document this API accepts.
const maxBodyBytes = 1 << 20

// BodyLimitMiddleware stops reading request bodies that are larger than maxBodyBytes.
func BodyLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		c.Next()
	}
}

// RecoveryMiddleware turns a panic into a generic 500 response and logs its details.
// Register it after StructuredLogger, so that the failed request is logged too.
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		err := fmt.Errorf("panic: %v", recovered)
		logger.Error(c, "panic recovered", "error", err, "stack", string(debug.Stack()))
		helper.WriteErrorResponse(c, helper.NewInternalServerError(err))
		c.Abort()
	})
}
