// Package calendar integrates Google Calendar so the AI module (and staff,
// via the admin endpoints) can create, query, cancel, and modify meetings.
//
// All Google API access goes through the Provider interface below — mirrors
// internal/telephony.CallProvider's approach, so swapping calendar backends
// later never requires touching internal/ai or the handlers.
package calendar

import (
	"context"
	"time"
)

type EventInput struct {
	Summary        string
	Description    string
	StartAt        time.Time
	EndAt          time.Time
	AttendeeEmails []string
}

type Event struct {
	ID       string
	Summary  string
	StartAt  time.Time
	EndAt    time.Time
	HTMLLink string
}

// Provider is the seam a real calendar backend (Google Calendar today,
// something else later) implements.
type Provider interface {
	CreateEvent(ctx context.Context, input EventInput) (Event, error)
	UpdateEvent(ctx context.Context, eventID string, input EventInput) (Event, error)
	CancelEvent(ctx context.Context, eventID string) error
	// IsAvailable reports whether the calendar has no conflicting events in
	// [start, end).
	IsAvailable(ctx context.Context, start, end time.Time) (bool, error)
}
