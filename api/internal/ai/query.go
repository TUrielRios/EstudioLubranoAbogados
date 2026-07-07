package ai

import (
	"context"

	"estudiolubrano/api/internal/platform/dbgen"
	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

// Read-side operations for the admin panel — kept separate from service.go
// so the conversation/tool-calling loop stays easy to follow.

func (s *Service) ListConversations(ctx context.Context, status string, page, pageSize int) ([]Conversation, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}

	rows, err := s.repo.List(ctx, status, int32(pageSize), int32((page-1)*pageSize))
	if err != nil {
		return nil, httpx.Internal("Error al listar conversaciones", err)
	}

	out := make([]Conversation, 0, len(rows))
	for _, row := range rows {
		out = append(out, toConversation(row))
	}
	return out, nil
}

func (s *Service) GetConversationDetail(ctx context.Context, id string) (ConversationDetail, error) {
	uid, err := idutil.ParseUUID(id)
	if err != nil {
		return ConversationDetail{}, httpx.BadRequest("ID inválido", err)
	}

	conv, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		return ConversationDetail{}, httpx.NotFound("Conversación no encontrada")
	}

	rows, err := s.repo.AllMessages(ctx, uid)
	if err != nil {
		return ConversationDetail{}, httpx.Internal("Error al obtener los mensajes", err)
	}

	messages := make([]Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, Message{
			ID:        idutil.ToString(row.ID),
			Role:      MessageRole(row.Role),
			Content:   row.Content,
			CreatedAt: row.CreatedAt.Time,
		})
	}

	return ConversationDetail{Conversation: toConversation(conv), Messages: messages}, nil
}

func toConversation(row dbgen.Conversation) Conversation {
	c := Conversation{
		ID:         idutil.ToString(row.ID),
		Channel:    Channel(row.Channel),
		ExternalID: row.ExternalID,
		Status:     ConversationStatus(row.Status),
		CreatedAt:  row.CreatedAt.Time,
		UpdatedAt:  row.UpdatedAt.Time,
	}
	if row.ContactID.Valid {
		c.ContactID = idutil.ToString(row.ContactID)
	}
	return c
}
