package calls

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/middleware"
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
	rg.POST("/next", h.next)
	rg.POST("/:id/finish", h.finish)
	rg.GET("/contact/:contactId", h.history)
}

// next always operates on the authenticated caller — an operator can only
// pull from their own queue, never someone else's.
func (h *Handler) next(c *gin.Context) {
	operadorID, _ := c.Get(middleware.ContextUserIDKey)
	resp, err := h.svc.Next(c.Request.Context(), operadorID.(string))
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, resp)
}

func (h *Handler) finish(c *gin.Context) {
	var req FinishCallRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	if err := h.svc.Finish(c.Request.Context(), c.Param("id"), req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, gin.H{"message": "Llamada registrada"})
}

func (h *Handler) history(c *gin.Context) {
	history, err := h.svc.History(c.Request.Context(), c.Param("contactId"))
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, history)
}
