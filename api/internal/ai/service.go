package ai

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/openai/openai-go/v2"

	"estudiolubrano/api/internal/calendar"
	"estudiolubrano/api/internal/platform/dbgen"
	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

const (
	maxToolIterations = 4
	historyWindow     = 20
)

type Service struct {
	client      *Client
	repo        *Repository
	calendarSvc *calendar.Service
	logger      *slog.Logger
}

func NewService(client *Client, repo *Repository, calendarSvc *calendar.Service, logger *slog.Logger) *Service {
	return &Service{client: client, repo: repo, calendarSvc: calendarSvc, logger: logger}
}

func (s *Service) IsConfigured() bool {
	return s.client != nil
}

// HandleInboundMessage is the entry point the Meta webhook calls for every
// inbound WhatsApp/Instagram message. It persists the message, runs the
// model (with tool calls for scheduling/escalation), persists the reply,
// and returns the text to send back to the user.
func (s *Service) HandleInboundMessage(ctx context.Context, channel Channel, externalID, text string) (string, error) {
	if !s.IsConfigured() {
		return "", httpx.Internal("La IA no está configurada — definí OPENAI_API_KEY", nil)
	}

	conv, err := s.repo.GetOrCreateConversation(ctx, channel, externalID)
	if err != nil {
		return "", httpx.Internal("Error al obtener la conversación", err)
	}

	if _, err := s.repo.CreateMessage(ctx, conv.ID, RoleUser, text, nil); err != nil {
		return "", httpx.Internal("Error al guardar el mensaje", err)
	}

	history, err := s.repo.RecentMessages(ctx, conv.ID, historyWindow)
	if err != nil {
		return "", httpx.Internal("Error al leer el historial", err)
	}

	messages := []openai.ChatCompletionMessageParamUnion{openai.SystemMessage(systemPrompt)}
	for _, m := range history {
		switch m.Role {
		case dbgen.MessageRoleUser:
			messages = append(messages, openai.UserMessage(m.Content))
		case dbgen.MessageRoleAssistant:
			messages = append(messages, openai.AssistantMessage(m.Content))
		}
	}

	finalText := s.runToolLoop(ctx, conv, messages)

	if _, err := s.repo.CreateMessage(ctx, conv.ID, RoleAssistant, finalText, nil); err != nil {
		s.logger.Error("failed to persist assistant reply", "error", err, "conversation_id", idutil.ToString(conv.ID))
	}

	return finalText, nil
}

func (s *Service) runToolLoop(ctx context.Context, conv dbgen.Conversation, messages []openai.ChatCompletionMessageParamUnion) string {
	for i := 0; i < maxToolIterations; i++ {
		resp, err := s.client.Complete(ctx, messages, tools())
		if err != nil {
			s.logger.Error("openai completion failed", "error", err, "conversation_id", idutil.ToString(conv.ID))
			return "Disculpá, tuvimos un problema técnico. Ya te va a contactar alguien del estudio."
		}
		if len(resp.Choices) == 0 {
			return "Disculpá, no pude procesar tu consulta. Ya te va a contactar alguien del estudio."
		}

		msg := resp.Choices[0].Message
		if len(msg.ToolCalls) == 0 {
			return msg.Content
		}

		assistantParam := msg.ToAssistantMessageParam()
		messages = append(messages, openai.ChatCompletionMessageParamUnion{OfAssistant: &assistantParam})
		for _, toolCall := range msg.ToolCalls {
			result := s.executeTool(ctx, conv, toolCall)
			messages = append(messages, openai.ToolMessage(result, toolCall.ID))
		}
	}

	// Ran out of iterations without a plain-text answer — hand off rather
	// than loop forever or return nothing.
	_ = s.repo.SetStatus(ctx, conv.ID, StatusEscalated)
	return "Tu consulta necesita atención personalizada. Ya te va a contactar alguien del estudio."
}

func (s *Service) executeTool(ctx context.Context, conv dbgen.Conversation, call openai.ChatCompletionMessageToolCallUnion) string {
	var args map[string]any
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return `{"error": "argumentos inválidos"}`
	}

	switch call.Function.Name {
	case toolEscalateToHuman:
		if err := s.repo.SetStatus(ctx, conv.ID, StatusEscalated); err != nil {
			return `{"error": "no se pudo derivar la conversación"}`
		}
		return `{"result": "derivado, alguien del estudio va a continuar la conversación"}`

	case toolCheckAvailability:
		start, end, err := parseRange(args)
		if err != nil {
			return `{"error": "` + err.Error() + `"}`
		}
		available, err := s.calendarSvc.CheckAvailability(ctx, start, end)
		if err != nil {
			return `{"error": "no se pudo consultar la disponibilidad"}`
		}
		return toJSON(map[string]any{"available": available})

	case toolScheduleMeeting:
		start, end, err := parseRange(args)
		if err != nil {
			return `{"error": "` + err.Error() + `"}`
		}
		summary, _ := args["summary"].(string)
		var attendees []string
		if email, ok := args["attendee_email"].(string); ok && email != "" {
			attendees = []string{email}
		}
		event, err := s.calendarSvc.ScheduleMeeting(ctx, idutil.ToString(conv.ID), "", summary, "", start, end, attendees)
		if err != nil {
			return `{"error": "no se pudo agendar la reunión"}`
		}
		return toJSON(map[string]any{"google_event_id": event.ID, "summary": event.Summary})

	case toolCancelMeeting:
		eventID, _ := args["google_event_id"].(string)
		if err := s.calendarSvc.CancelMeeting(ctx, eventID); err != nil {
			return `{"error": "no se pudo cancelar la reunión"}`
		}
		return `{"result": "reunión cancelada"}`

	default:
		return `{"error": "herramienta desconocida"}`
	}
}

func parseRange(args map[string]any) (time.Time, time.Time, error) {
	startStr, _ := args["start"].(string)
	endStr, _ := args["end"].(string)
	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}

func toJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return `{"error": "error interno"}`
	}
	return string(raw)
}
