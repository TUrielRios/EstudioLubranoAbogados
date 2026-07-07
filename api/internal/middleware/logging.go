package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const contextLoggerKey = "logger"

// RequestLogger attaches a request-scoped logger (carrying a request id) to
// the Gin context and logs one structured line per request on completion.
func RequestLogger(base *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.NewString()
		reqLogger := base.With("request_id", requestID)
		c.Set(contextLoggerKey, reqLogger)
		c.Header("X-Request-Id", requestID)

		start := time.Now()
		c.Next()

		userID, _ := c.Get(ContextUserIDKey)
		reqLogger.Info("request",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"user_id", userID,
		)
	}
}

// ginLogger retrieves the request-scoped logger set by RequestLogger,
// falling back to the default logger if called before that middleware runs
// (e.g. in a very early abort).
func ginLogger(c *gin.Context) *slog.Logger {
	if v, ok := c.Get(contextLoggerKey); ok {
		if l, ok := v.(*slog.Logger); ok {
			return l
		}
	}
	return slog.Default()
}
