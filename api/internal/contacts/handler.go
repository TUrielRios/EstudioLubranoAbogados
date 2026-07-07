package contacts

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
	rg.POST("", h.create)
	rg.GET("", h.list)
	rg.GET("/:id", h.get)
	rg.PUT("/:id", h.update)
	rg.DELETE("/:id", h.delete)
	rg.POST("/:id/asignar/:operadorId", h.assignOperador)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateContactRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	contact, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 201, contact)
}

func (h *Handler) list(c *gin.Context) {
	var q ListContactsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		httpx.HandleError(c, h.logger, httpx.BadRequest("Parámetros de búsqueda inválidos", err))
		return
	}
	result, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, result)
}

func (h *Handler) get(c *gin.Context) {
	contact, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, contact)
}

func (h *Handler) update(c *gin.Context) {
	var req UpdateContactRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	contact, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, contact)
}

func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, gin.H{"message": "Contacto eliminado"})
}

func (h *Handler) assignOperador(c *gin.Context) {
	if err := h.svc.AssignOperador(c.Request.Context(), c.Param("id"), c.Param("operadorId")); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, gin.H{"message": "Operador asignado"})
}
