package ai

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// MetaConfig holds the Meta (WhatsApp Cloud API + Instagram Messaging)
// credentials. All values come from environment variables — see
// .env.example. GraphAPIVersion has a sane hardcoded default since it's not
// a secret and rarely needs to change.
type MetaConfig struct {
	AppSecret       string
	VerifyToken     string
	AccessToken     string
	PhoneNumberID   string // WhatsApp Cloud API sender
	GraphAPIVersion string
}

func (c MetaConfig) IsConfigured() bool {
	return c.AppSecret != "" && c.AccessToken != ""
}

func (c MetaConfig) graphVersion() string {
	if c.GraphAPIVersion == "" {
		return "v21.0"
	}
	return c.GraphAPIVersion
}

// verifySignature checks Meta's X-Hub-Signature-256 header (HMAC-SHA256 of
// the raw request body, keyed with the app secret) — required so the
// webhook only acts on requests that actually came from Meta.
func verifySignature(appSecret string, body []byte, signatureHeader string) bool {
	const prefix = "sha256="
	if len(signatureHeader) <= len(prefix) || signatureHeader[:len(prefix)] != prefix {
		return false
	}
	expected := signatureHeader[len(prefix):]

	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	computed := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(computed))
}

// MetaSender sends the AI's reply back to the user on whichever channel
// they wrote in from.
type MetaSender struct {
	cfg        MetaConfig
	httpClient *http.Client
}

func NewMetaSender(cfg MetaConfig) *MetaSender {
	return &MetaSender{cfg: cfg, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

func (s *MetaSender) SendText(ctx context.Context, channel Channel, externalID, text string) error {
	switch channel {
	case ChannelWhatsApp:
		return s.sendWhatsApp(ctx, externalID, text)
	case ChannelInstagram:
		return s.sendInstagram(ctx, externalID, text)
	default:
		return fmt.Errorf("canal desconocido: %s", channel)
	}
}

func (s *MetaSender) sendWhatsApp(ctx context.Context, toPhone, text string) error {
	url := fmt.Sprintf("https://graph.facebook.com/%s/%s/messages", s.cfg.graphVersion(), s.cfg.PhoneNumberID)
	body := map[string]any{
		"messaging_product": "whatsapp",
		"to":                toPhone,
		"type":              "text",
		"text":              map[string]any{"body": text},
	}
	return s.post(ctx, url, body)
}

func (s *MetaSender) sendInstagram(ctx context.Context, recipientID, text string) error {
	url := fmt.Sprintf("https://graph.facebook.com/%s/me/messages", s.cfg.graphVersion())
	body := map[string]any{
		"recipient": map[string]any{"id": recipientID},
		"message":   map[string]any{"text": text},
	}
	return s.post(ctx, url, body)
}

func (s *MetaSender) post(ctx context.Context, url string, body map[string]any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("meta graph api respondió %d", resp.StatusCode)
	}
	return nil
}

// --- Inbound webhook payload shapes (loosely typed on purpose — Meta's
// payloads carry many fields we don't use; we only decode what we need) ---

type metaWebhookPayload struct {
	Object string             `json:"object"`
	Entry  []metaEntryPayload `json:"entry"`
}

type metaEntryPayload struct {
	Changes   []metaChangePayload    `json:"changes"`   // WhatsApp
	Messaging []metaMessagingPayload `json:"messaging"` // Instagram
}

type metaChangePayload struct {
	Field string `json:"field"`
	Value struct {
		Messages []struct {
			From string `json:"from"`
			Text struct {
				Body string `json:"body"`
			} `json:"text"`
			Type string `json:"type"`
		} `json:"messages"`
	} `json:"value"`
}

type metaMessagingPayload struct {
	Sender struct {
		ID string `json:"id"`
	} `json:"sender"`
	Message struct {
		Text string `json:"text"`
	} `json:"message"`
}

// InboundMessage is one normalized inbound message extracted from a webhook
// payload, regardless of which channel it came from.
type InboundMessage struct {
	Channel    Channel
	ExternalID string
	Text       string
}

// ExtractInboundMessages parses a raw Meta webhook body into normalized
// messages. Non-text messages (images, reactions, status updates, etc.) are
// skipped — this bot only handles text for now.
func ExtractInboundMessages(body []byte) ([]InboundMessage, error) {
	var payload metaWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	var out []InboundMessage
	for _, entry := range payload.Entry {
		switch payload.Object {
		case "whatsapp_business_account":
			for _, change := range entry.Changes {
				for _, m := range change.Value.Messages {
					if m.Type != "text" || m.Text.Body == "" {
						continue
					}
					out = append(out, InboundMessage{Channel: ChannelWhatsApp, ExternalID: m.From, Text: m.Text.Body})
				}
			}
		case "instagram":
			for _, m := range entry.Messaging {
				if m.Message.Text == "" {
					continue
				}
				out = append(out, InboundMessage{Channel: ChannelInstagram, ExternalID: m.Sender.ID, Text: m.Message.Text})
			}
		}
	}
	return out, nil
}
