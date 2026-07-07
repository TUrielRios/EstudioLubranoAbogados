package calendar

import "time"

type UpcomingEvent struct {
	ID      string    `json:"id"`
	Summary string    `json:"summary"`
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
	Status  string    `json:"status"`
}
