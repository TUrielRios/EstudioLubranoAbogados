package calendar

type CreateMeetingRequest struct {
	Summary        string   `json:"summary" binding:"required"`
	Description    string   `json:"description"`
	StartAt        string   `json:"start_at" binding:"required"` // RFC3339
	EndAt          string   `json:"end_at" binding:"required"`   // RFC3339
	ContactID      string   `json:"contact_id"`
	AttendeeEmails []string `json:"attendee_emails"`
}
