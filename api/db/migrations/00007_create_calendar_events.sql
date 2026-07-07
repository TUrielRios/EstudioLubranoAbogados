-- +goose Up
CREATE TYPE calendar_event_status AS ENUM ('scheduled', 'canceled');

CREATE TABLE calendar_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Null when created by staff directly rather than via an AI conversation.
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    contact_id      UUID REFERENCES contacts(id) ON DELETE SET NULL,
    google_event_id TEXT NOT NULL,
    summary         TEXT NOT NULL,
    start_at        TIMESTAMPTZ NOT NULL,
    end_at          TIMESTAMPTZ NOT NULL,
    status          calendar_event_status NOT NULL DEFAULT 'scheduled',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_calendar_events_google_event_id ON calendar_events (google_event_id);
CREATE INDEX idx_calendar_events_conversation_id ON calendar_events (conversation_id);
CREATE INDEX idx_calendar_events_start_at ON calendar_events (start_at);

CREATE TRIGGER trg_calendar_events_updated_at
    BEFORE UPDATE ON calendar_events
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE IF EXISTS calendar_events;
DROP TYPE IF EXISTS calendar_event_status;
