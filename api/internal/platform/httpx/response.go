package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// OK writes a successful response wrapped in the shared {"data": ...} envelope.
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// HandleError writes the shared {"error": {...}} envelope for a handler
// error. Known *AppError values map to their declared status/code; any other
// error is logged and returned to the client as an opaque 500 so internals
// are never leaked.
func HandleError(c *gin.Context, logger *slog.Logger, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.HTTPStatus >= http.StatusInternalServerError {
			logger.Error("request failed", "code", appErr.Code, "error", appErr.Error())
		}
		c.JSON(appErr.HTTPStatus, gin.H{"error": gin.H{
			"code":    appErr.Code,
			"message": appErr.Message,
		}})
		return
	}

	logger.Error("unhandled request error", "error", err.Error())
	c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{
		"code":    "internal_error",
		"message": "Ocurrió un error inesperado",
	}})
}
