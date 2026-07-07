package excel

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/platform/httpx"
)

const maxUploadBytes = 20 << 20 // 20 MB — enough for large contact lists without allowing runaway uploads

type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/preview", h.preview)
	rg.POST("/confirm", h.confirm)
}

func (h *Handler) preview(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBytes)

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		httpx.HandleError(c, h.logger, httpx.BadRequest("No se recibió el archivo", err))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		httpx.HandleError(c, h.logger, httpx.BadRequest("No se pudo leer el archivo", err))
		return
	}

	result, err := h.svc.Preview(c.Request.Context(), data)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	httpx.OK(c, 200, result)
}

func (h *Handler) confirm(c *gin.Context) {
	var req ConfirmRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	result, err := h.svc.Confirm(c.Request.Context(), req.ImportSessionID)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	httpx.OK(c, 200, result)
}
