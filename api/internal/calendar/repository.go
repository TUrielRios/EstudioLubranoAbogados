package calendar

import (
	"context"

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

func (r *Repository) Create(ctx context.Context, conversationID, contactID pgtype.UUID, googleEventID, summary string, startAt, endAt pgtype.Timestamptz) (dbgen.CalendarEvent, error) {
	return r.q.CreateCalendarEvent(ctx, dbgen.CreateCalendarEventParams{
		ConversationID: conversationID,
		ContactID:      contactID,
		GoogleEventID:  googleEventID,
		Summary:        summary,
		StartAt:        startAt,
		EndAt:          endAt,
	})
}

func (r *Repository) GetByGoogleID(ctx context.Context, googleEventID string) (dbgen.CalendarEvent, error) {
	return r.q.GetCalendarEventByGoogleID(ctx, googleEventID)
}

func (r *Repository) Cancel(ctx context.Context, googleEventID string) error {
	return r.q.CancelCalendarEvent(ctx, googleEventID)
}

func (r *Repository) ListUpcoming(ctx context.Context, limit int32) ([]dbgen.CalendarEvent, error) {
	return r.q.ListUpcomingCalendarEvents(ctx, limit)
}
