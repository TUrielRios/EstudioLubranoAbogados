// Package ai handles WhatsApp/Instagram conversational AI: answering
// questions, gathering information, detecting intent, scheduling meetings
// via internal/calendar, escalating to staff when needed, and logging every
// conversation turn.
//
// Provider: OpenAI (GPT-5 Nano), chosen for cost — this is intentionally NOT
// an Anthropic/Claude integration. All OpenAI usage is isolated to client.go
// so the provider can be swapped later without touching the conversation
// logic in service.go, mirroring internal/telephony.CallProvider's approach.
package ai

import "time"

type Channel string

const (
	ChannelWhatsApp  Channel = "whatsapp"
	ChannelInstagram Channel = "instagram"
)

type ConversationStatus string

const (
	StatusActive    ConversationStatus = "active"
	StatusEscalated ConversationStatus = "escalated"
	StatusClosed    ConversationStatus = "closed"
)

type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleSystem    MessageRole = "system"
)

type Conversation struct {
	ID         string             `json:"id"`
	Channel    Channel            `json:"channel"`
	ExternalID string             `json:"external_id"`
	ContactID  string             `json:"contact_id,omitempty"`
	Status     ConversationStatus `json:"status"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

type Message struct {
	ID        string      `json:"id"`
	Role      MessageRole `json:"role"`
	Content   string      `json:"content"`
	CreatedAt time.Time   `json:"created_at"`
}

type ConversationDetail struct {
	Conversation
	Messages []Message `json:"messages"`
}
