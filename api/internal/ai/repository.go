package ai

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"estudiolubrano/api/internal/platform/dbgen"
)

type Repository struct {
	q *dbgen.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{q: dbgen.New(pool)}
}

func (r *Repository) GetOrCreateConversation(ctx context.Context, channel Channel, externalID string) (dbgen.Conversation, error) {
	existing, err := r.q.GetConversationByChannelExternal(ctx, dbgen.GetConversationByChannelExternalParams{
		Channel:    dbgen.ConversationChannel(channel),
		ExternalID: externalID,
	})
	if err == nil {
		return existing, nil
	}

	return r.q.CreateConversation(ctx, dbgen.CreateConversationParams{
		Channel:    dbgen.ConversationChannel(channel),
		ExternalID: externalID,
	})
}

func (r *Repository) GetByID(ctx context.Context, id pgtype.UUID) (dbgen.Conversation, error) {
	return r.q.GetConversationByID(ctx, id)
}

func (r *Repository) SetStatus(ctx context.Context, id pgtype.UUID, status ConversationStatus) error {
	return r.q.SetConversationStatus(ctx, dbgen.SetConversationStatusParams{
		ID:     id,
		Status: dbgen.ConversationStatus(status),
	})
}

func (r *Repository) List(ctx context.Context, status string, limit, offset int32) ([]dbgen.Conversation, error) {
	return r.q.ListConversations(ctx, dbgen.ListConversationsParams{
		Status: nullStatus(status),
		Limit:  limit,
		Offset: offset,
	})
}

func (r *Repository) CreateMessage(ctx context.Context, conversationID pgtype.UUID, role MessageRole, content string, toolMetadata any) (dbgen.Message, error) {
	var raw []byte
	if toolMetadata != nil {
		raw, _ = json.Marshal(toolMetadata)
	}
	return r.q.CreateMessage(ctx, dbgen.CreateMessageParams{
		ConversationID: conversationID,
		Role:           dbgen.MessageRole(role),
		Content:        content,
		ToolMetadata:   raw,
	})
}

// RecentMessages returns up to limit messages, oldest-first, for building
// the LLM's context window.
func (r *Repository) RecentMessages(ctx context.Context, conversationID pgtype.UUID, limit int32) ([]dbgen.Message, error) {
	rows, err := r.q.ListRecentMessagesByConversation(ctx, dbgen.ListRecentMessagesByConversationParams{
		ConversationID: conversationID,
		Limit:          limit,
	})
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}

func (r *Repository) AllMessages(ctx context.Context, conversationID pgtype.UUID) ([]dbgen.Message, error) {
	return r.q.ListMessagesByConversation(ctx, conversationID)
}

func nullStatus(v string) dbgen.NullConversationStatus {
	if v == "" {
		return dbgen.NullConversationStatus{Valid: false}
	}
	return dbgen.NullConversationStatus{ConversationStatus: dbgen.ConversationStatus(v), Valid: true}
}
