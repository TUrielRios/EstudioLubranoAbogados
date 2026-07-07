package users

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

// RegisterRoutes is mounted under a group that already requires the "admin"
// role (see server/router.go) — no per-handler role checks needed here.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("", h.create)
	rg.GET("", h.list)
	rg.PUT("/:id", h.update)
	rg.DELETE("/:id", h.deactivate)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateUserRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	user, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	httpx.OK(c, 201, user)
}

func (h *Handler) list(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, list)
}

func (h *Handler) update(c *gin.Context) {
	var req UpdateUserRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	user, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	httpx.OK(c, 200, user)
}

func (h *Handler) deactivate(c *gin.Context) {
	if err := h.svc.Deactivate(c.Request.Context(), c.Param("id")); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, gin.H{"message": "Usuario deshabilitado"})
}
