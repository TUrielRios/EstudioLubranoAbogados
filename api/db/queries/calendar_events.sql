-- name: CreateCalendarEvent :one
INSERT INTO calendar_events (conversation_id, contact_id, google_event_id, summary, start_at, end_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetCalendarEventByGoogleID :one
SELECT * FROM calendar_events WHERE google_event_id = $1;

-- name: CancelCalendarEvent :exec
UPDATE calendar_events SET status = 'canceled' WHERE google_event_id = $1;

-- name: ListUpcomingCalendarEvents :many
SELECT * FROM calendar_events
WHERE status = 'scheduled' AND start_at >= now()
ORDER BY start_at ASC
LIMIT $1;
