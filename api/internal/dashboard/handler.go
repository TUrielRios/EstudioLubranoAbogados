package dashboard

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/platform/httpx"
)

type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/summary", h.summary)
}

func (h *Handler) summary(c *gin.Context) {
	summary, err := h.svc.Summary(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, summary)
}
