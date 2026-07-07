package calendar

import (
	"log/slog"
	"time"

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
	rg.GET("/meetings", h.listUpcoming)
	rg.POST("/meetings", h.createMeeting)
	rg.DELETE("/meetings/:googleEventId", h.cancelMeeting)
}

func (h *Handler) listUpcoming(c *gin.Context) {
	events, err := h.svc.ListUpcoming(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, events)
}

func (h *Handler) createMeeting(c *gin.Context) {
	var req CreateMeetingRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	start, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		httpx.HandleError(c, h.logger, httpx.BadRequest("start_at inválido, usar formato RFC3339", err))
		return
	}
	end, err := time.Parse(time.RFC3339, req.EndAt)
	if err != nil {
		httpx.HandleError(c, h.logger, httpx.BadRequest("end_at inválido, usar formato RFC3339", err))
		return
	}

	event, svcErr := h.svc.ScheduleMeeting(c.Request.Context(), "", req.ContactID, req.Summary, req.Description, start, end, req.AttendeeEmails)
	if svcErr != nil {
		httpx.HandleError(c, h.logger, svcErr)
		return
	}

	httpx.OK(c, 201, event)
}

func (h *Handler) cancelMeeting(c *gin.Context) {
	if err := h.svc.CancelMeeting(c.Request.Context(), c.Param("googleEventId")); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, gin.H{"message": "Reunión cancelada"})
}
