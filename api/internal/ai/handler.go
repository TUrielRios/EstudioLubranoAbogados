package ai

import (
	"log/slog"
	"strconv"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/platform/httpx"
)

// Handler exposes read-only admin endpoints so staff can review AI
// conversations — sending/receiving happens exclusively through
// WebhookHandler.
type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/conversations", h.list)
	rg.GET("/conversations/:id", h.detail)
}

func (h *Handler) list(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	conversations, err := h.svc.ListConversations(c.Request.Context(), c.Query("status"), page, pageSize)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, conversations)
}

func (h *Handler) detail(c *gin.Context) {
	detail, err := h.svc.GetConversationDetail(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, detail)
}
