package calendar

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	calendarapi "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"

	"estudiolubrano/api/internal/platform/httpx"
)

// GoogleConfig holds the OAuth2 refresh-token credentials for one Google
// account's calendar. A refresh token (rather than a service account with
// domain-wide delegation) is the simplest setup for a single shared firm
// calendar and doesn't require Google Workspace admin access.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RefreshToken string
	CalendarID   string // defaults to "primary" if empty
	Timezone     string // IANA name, e.g. "America/Argentina/Buenos_Aires"
}

func (c GoogleConfig) IsConfigured() bool {
	return c.ClientID != "" && c.ClientSecret != "" && c.RefreshToken != ""
}

type GoogleProvider struct {
	svc        *calendarapi.Service
	calendarID string
	timezone   string
}

func NewGoogleProvider(ctx context.Context, cfg GoogleConfig) (*GoogleProvider, error) {
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     google.Endpoint,
	}
	tokenSource := oauthCfg.TokenSource(ctx, &oauth2.Token{RefreshToken: cfg.RefreshToken})

	svc, err := calendarapi.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("create google calendar service: %w", err)
	}

	calendarID := cfg.CalendarID
	if calendarID == "" {
		calendarID = "primary"
	}
	timezone := cfg.Timezone
	if timezone == "" {
		timezone = "America/Argentina/Buenos_Aires"
	}

	return &GoogleProvider{svc: svc, calendarID: calendarID, timezone: timezone}, nil
}

func (g *GoogleProvider) CreateEvent(ctx context.Context, input EventInput) (Event, error) {
	event := g.toAPIEvent(input)
	created, err := g.svc.Events.Insert(g.calendarID, event).Context(ctx).Do()
	if err != nil {
		return Event{}, httpx.Internal("Error al crear el evento en Google Calendar", err)
	}
	return g.fromAPIEvent(created), nil
}

func (g *GoogleProvider) UpdateEvent(ctx context.Context, eventID string, input EventInput) (Event, error) {
	event := g.toAPIEvent(input)
	updated, err := g.svc.Events.Update(g.calendarID, eventID, event).Context(ctx).Do()
	if err != nil {
		return Event{}, httpx.Internal("Error al modificar el evento en Google Calendar", err)
	}
	return g.fromAPIEvent(updated), nil
}

func (g *GoogleProvider) CancelEvent(ctx context.Context, eventID string) error {
	if err := g.svc.Events.Delete(g.calendarID, eventID).Context(ctx).Do(); err != nil {
		return httpx.Internal("Error al cancelar el evento en Google Calendar", err)
	}
	return nil
}

func (g *GoogleProvider) IsAvailable(ctx context.Context, start, end time.Time) (bool, error) {
	resp, err := g.svc.Freebusy.Query(&calendarapi.FreeBusyRequest{
		TimeMin: start.Format(time.RFC3339),
		TimeMax: end.Format(time.RFC3339),
		Items:   []*calendarapi.FreeBusyRequestItem{{Id: g.calendarID}},
	}).Context(ctx).Do()
	if err != nil {
		return false, httpx.Internal("Error al consultar disponibilidad en Google Calendar", err)
	}

	cal, ok := resp.Calendars[g.calendarID]
	if !ok {
		return true, nil
	}
	return len(cal.Busy) == 0, nil
}

func (g *GoogleProvider) toAPIEvent(input EventInput) *calendarapi.Event {
	attendees := make([]*calendarapi.EventAttendee, 0, len(input.AttendeeEmails))
	for _, email := range input.AttendeeEmails {
		attendees = append(attendees, &calendarapi.EventAttendee{Email: email})
	}

	return &calendarapi.Event{
		Summary:     input.Summary,
		Description: input.Description,
		Start: &calendarapi.EventDateTime{
			DateTime: input.StartAt.Format(time.RFC3339),
			TimeZone: g.timezone,
		},
		End: &calendarapi.EventDateTime{
			DateTime: input.EndAt.Format(time.RFC3339),
			TimeZone: g.timezone,
		},
		Attendees: attendees,
	}
}

func (g *GoogleProvider) fromAPIEvent(e *calendarapi.Event) Event {
	start, _ := time.Parse(time.RFC3339, e.Start.DateTime)
	end, _ := time.Parse(time.RFC3339, e.End.DateTime)
	return Event{
		ID:       e.Id,
		Summary:  e.Summary,
		StartAt:  start,
		EndAt:    end,
		HTMLLink: e.HtmlLink,
	}
}
