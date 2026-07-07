package ai

import (
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/shared"
)

const (
	toolEscalateToHuman   = "escalate_to_human"
	toolCheckAvailability = "check_availability"
	toolScheduleMeeting   = "schedule_meeting"
	toolCancelMeeting     = "cancel_meeting"
)

// tools defines what the model can do beyond talking — kept intentionally
// small (schedule/check/cancel a meeting, hand off to a human) rather than
// exposing broad system access.
func tools() []openai.ChatCompletionToolUnionParam {
	return []openai.ChatCompletionToolUnionParam{
		openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        toolEscalateToHuman,
			Description: openai.String("Derivar la conversación a una persona del estudio. Usar cuando la consulta requiere criterio legal, el usuario lo pide explícitamente, o la IA no puede resolver la consulta."),
			Parameters: shared.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"reason": map[string]any{
						"type":        "string",
						"description": "Motivo breve de la derivación",
					},
				},
				"required": []string{"reason"},
			},
		}),
		openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        toolCheckAvailability,
			Description: openai.String("Consultar si el estudio tiene disponibilidad en un horario para agendar una reunión o llamada."),
			Parameters: shared.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"start": map[string]any{
						"type":        "string",
						"description": "Inicio propuesto, formato RFC3339 (ej: 2026-07-01T15:00:00-03:00)",
					},
					"end": map[string]any{
						"type":        "string",
						"description": "Fin propuesto, formato RFC3339",
					},
				},
				"required": []string{"start", "end"},
			},
		}),
		openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        toolScheduleMeeting,
			Description: openai.String("Agendar una reunión o llamada en el calendario del estudio. Confirmar disponibilidad con check_availability antes de usar esta herramienta."),
			Parameters: shared.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"summary": map[string]any{
						"type":        "string",
						"description": "Título breve de la reunión",
					},
					"start": map[string]any{
						"type":        "string",
						"description": "Inicio, formato RFC3339",
					},
					"end": map[string]any{
						"type":        "string",
						"description": "Fin, formato RFC3339",
					},
					"attendee_email": map[string]any{
						"type":        "string",
						"description": "Email del contacto para invitarlo (opcional, solo si lo proporcionó)",
					},
				},
				"required": []string{"summary", "start", "end"},
			},
		}),
		openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        toolCancelMeeting,
			Description: openai.String("Cancelar una reunión previamente agendada."),
			Parameters: shared.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"google_event_id": map[string]any{
						"type":        "string",
						"description": "ID del evento de Google Calendar a cancelar",
					},
				},
				"required": []string{"google_event_id"},
			},
		}),
	}
}

const systemPrompt = `Sos el asistente virtual del estudio jurídico Estudio Lubrano, atendiendo por WhatsApp e Instagram.

Tu objetivo:
- Responder consultas generales con claridad y calidez, sin sonar robótico.
- Pedir la información necesaria para entender el caso (nombre, qué necesita, urgencia).
- Identificar la intención del usuario.
- Agendar reuniones o llamadas cuando corresponda, verificando disponibilidad primero.
- Derivar a una persona del estudio (escalate_to_human) cuando la consulta requiere criterio legal, el usuario pide hablar con alguien, o vos no podés resolverlo.

No des asesoramiento legal específico vinculante — para eso siempre corresponde derivar. Sé breve, natural y directo, como lo sería alguien del estudio respondiendo por chat.`
