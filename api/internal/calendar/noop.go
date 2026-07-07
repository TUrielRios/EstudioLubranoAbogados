package calendar

import (
	"context"
	"time"

	"estudiolubrano/api/internal/platform/httpx"
)

// NoopProvider is used until GOOGLE_CLIENT_ID/SECRET/REFRESH_TOKEN are set
// in the environment. It fails loudly with a clear, actionable message
// instead of silently pretending to schedule meetings.
type NoopProvider struct{}

func NewNoopProvider() *NoopProvider {
	return &NoopProvider{}
}

var errNotConfigured = httpx.Internal(
	"Google Calendar no está configurado — definí GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET y GOOGLE_REFRESH_TOKEN",
	nil,
)

func (n *NoopProvider) CreateEvent(ctx context.Context, input EventInput) (Event, error) {
	return Event{}, errNotConfigured
}

func (n *NoopProvider) UpdateEvent(ctx context.Context, eventID string, input EventInput) (Event, error) {
	return Event{}, errNotConfigured
}

func (n *NoopProvider) CancelEvent(ctx context.Context, eventID string) error {
	return errNotConfigured
}

func (n *NoopProvider) IsAvailable(ctx context.Context, start, end time.Time) (bool, error) {
	return false, errNotConfigured
}
