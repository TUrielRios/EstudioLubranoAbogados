package telephony

import (
	"context"

	"github.com/google/uuid"
)

// MockProvider is the default CallProvider until a real VoIP/SIP provider
// (Twilio or otherwise) is chosen and wired in. It never leaves the process
// — no audio, no external calls — so the rest of the system can be built
// and tested end-to-end without telephony infrastructure.
type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) PlaceCall(ctx context.Context, req PlaceCallRequest) (PlaceCallResult, error) {
	return PlaceCallResult{
		ProviderCallID: "mock_" + uuid.NewString(),
		Status:         CallStatusInProgress,
	}, nil
}

func (m *MockProvider) EndCall(ctx context.Context, providerCallID string) error {
	return nil
}

func (m *MockProvider) RecordingURL(ctx context.Context, providerCallID string) (string, error) {
	return "", nil
}
