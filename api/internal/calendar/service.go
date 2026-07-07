package calendar

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

// Service ties the Provider (talks to Google) together with the repository
// (local audit trail used by the admin panel and to resolve our own
// google_event_id -> conversation/contact links).
type Service struct {
	provider Provider
	repo     *Repository
}

func NewService(provider Provider, repo *Repository) *Service {
	return &Service{provider: provider, repo: repo}
}

// ScheduleMeeting is the entry point both the AI tool-calling loop and the
// admin "create meeting" endpoint use. conversationID/contactID are
// optional — pass "" when not applicable.
func (s *Service) ScheduleMeeting(ctx context.Context, conversationID, contactID, summary, description string, start, end time.Time, attendeeEmails []string) (Event, error) {
	event, err := s.provider.CreateEvent(ctx, EventInput{
		Summary:        summary,
		Description:    description,
		StartAt:        start,
		EndAt:          end,
		AttendeeEmails: attendeeEmails,
	})
	if err != nil {
		return Event{}, err
	}

	convID, contID := optionalUUID(conversationID), optionalUUID(contactID)
	if _, err := s.repo.Create(ctx, convID, contID, event.ID, event.Summary,
		pgtype.Timestamptz{Time: event.StartAt, Valid: true},
		pgtype.Timestamptz{Time: event.EndAt, Valid: true},
	); err != nil {
		return Event{}, httpx.Internal("Se creó el evento en Google Calendar pero no se pudo guardar el registro local", err)
	}

	return event, nil
}

func (s *Service) CancelMeeting(ctx context.Context, googleEventID string) error {
	if err := s.provider.CancelEvent(ctx, googleEventID); err != nil {
		return err
	}
	return s.repo.Cancel(ctx, googleEventID)
}

func (s *Service) CheckAvailability(ctx context.Context, start, end time.Time) (bool, error) {
	return s.provider.IsAvailable(ctx, start, end)
}

func (s *Service) ListUpcoming(ctx context.Context) ([]UpcomingEvent, error) {
	rows, err := s.repo.ListUpcoming(ctx, 50)
	if err != nil {
		return nil, httpx.Internal("Error al listar reuniones", err)
	}

	events := make([]UpcomingEvent, 0, len(rows))
	for _, row := range rows {
		events = append(events, UpcomingEvent{
			ID:      row.GoogleEventID,
			Summary: row.Summary,
			StartAt: row.StartAt.Time,
			EndAt:   row.EndAt.Time,
			Status:  string(row.Status),
		})
	}
	return events, nil
}

func optionalUUID(id string) pgtype.UUID {
	if id == "" {
		return pgtype.UUID{}
	}
	parsed, err := idutil.ParseUUID(id)
	if err != nil {
		return pgtype.UUID{}
	}
	return parsed
}
