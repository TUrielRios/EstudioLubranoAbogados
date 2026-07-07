// Package telephony encapsulates all VoIP/SIP provider integration behind
// one interface, so swapping providers (or wiring in a real one for the
// first time) never requires touching the calls module or any handler.
package telephony

import "context"

type CallStatus string

const (
	CallStatusRinging    CallStatus = "ringing"
	CallStatusInProgress CallStatus = "in_progress"
	CallStatusCompleted  CallStatus = "completed"
	CallStatusFailed     CallStatus = "failed"
)

type PlaceCallRequest struct {
	ToNumber   string
	OperadorID string
	CallID     string // internal calls.id, used to correlate provider webhooks back to our record
}

type PlaceCallResult struct {
	ProviderCallID string
	Status         CallStatus
}

// CallProvider is the seam a real VoIP integration (e.g. Twilio) implements.
// Everything in internal/calls talks to this interface, never to a provider
// SDK directly.
type CallProvider interface {
	// PlaceCall originates a call from the operator's softphone to the
	// contact's number.
	PlaceCall(ctx context.Context, req PlaceCallRequest) (PlaceCallResult, error)

	// EndCall terminates an in-progress call.
	EndCall(ctx context.Context, providerCallID string) error

	// RecordingURL returns the recording URL for a completed call, once
	// available. Empty string if not yet ready or not supported.
	RecordingURL(ctx context.Context, providerCallID string) (string, error)
}
