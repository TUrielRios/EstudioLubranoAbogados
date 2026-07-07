package ai

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// WebhookHandler is public (no JWT) — Meta calls it directly. Authenticity
// is verified via the signature check in handleEvents instead.
type WebhookHandler struct {
	svc    *Service
	meta   MetaConfig
	sender *MetaSender
	logger *slog.Logger
}

func NewWebhookHandler(svc *Service, meta MetaConfig, sender *MetaSender, logger *slog.Logger) *WebhookHandler {
	return &WebhookHandler{svc: svc, meta: meta, sender: sender, logger: logger}
}

func (h *WebhookHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/webhooks/meta", h.verify)
	rg.POST("/webhooks/meta", h.handleEvents)
}

// verify handles Meta's one-time webhook subscription handshake:
// https://developers.facebook.com/docs/graph-api/webhooks/getting-started#verification-requests
func (h *WebhookHandler) verify(c *gin.Context) {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode != "subscribe" || h.meta.VerifyToken == "" || token != h.meta.VerifyToken {
		c.Status(http.StatusForbidden)
		return
	}

	c.String(http.StatusOK, challenge)
}

func (h *WebhookHandler) handleEvents(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	if h.meta.AppSecret != "" && !verifySignature(h.meta.AppSecret, body, c.GetHeader("X-Hub-Signature-256")) {
		h.logger.Warn("meta webhook signature mismatch")
		c.Status(http.StatusForbidden)
		return
	}

	// Always ack 200 once the request is authenticated — Meta retries
	// aggressively on non-2xx, and processing failures are logged instead of
	// surfaced as webhook errors.
	c.Status(http.StatusOK)

	messages, err := ExtractInboundMessages(body)
	if err != nil {
		h.logger.Error("failed to parse meta webhook payload", "error", err)
		return
	}

	for _, m := range messages {
		h.handleOne(c, m)
	}
}

func (h *WebhookHandler) handleOne(c *gin.Context, m InboundMessage) {
	ctx := c.Request.Context()

	reply, err := h.svc.HandleInboundMessage(ctx, m.Channel, m.ExternalID, m.Text)
	if err != nil {
		h.logger.Error("failed to handle inbound message", "error", err, "channel", m.Channel)
		return
	}

	if err := h.sender.SendText(ctx, m.Channel, m.ExternalID, reply); err != nil {
		h.logger.Error("failed to send reply", "error", err, "channel", m.Channel)
	}
}
