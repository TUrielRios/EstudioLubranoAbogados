package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Recovery converts a panic in any handler into a logged 500 response
// instead of crashing the process.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				ginLogger(c).Error("panic recovered", "error", r, "path", c.FullPath())
				c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{
					"code":    "internal_error",
					"message": "Ocurrió un error inesperado",
				}})
				c.Abort()
			}
		}()
		c.Next()
	}
}
