-- +goose Up
CREATE TYPE call_resultado AS ENUM (
    'exitosa',
    'no_contestada',
    'ocupado',
    'numero_erroneo',
    'reagendar',
    'no_interesado'
);

CREATE TABLE calls (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contact_id    UUID NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    operador_id   UUID REFERENCES users(id) ON DELETE SET NULL,
    resultado     call_resultado,
    observaciones TEXT,
    duracion_seg  INTEGER,
    -- Telephony integration fields — populated once a real VoIP provider is
    -- wired in behind internal/telephony.CallProvider; null until then.
    recording_url TEXT,
    provider_call_id TEXT,
    started_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at      TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_calls_contact_id ON calls (contact_id);
CREATE INDEX idx_calls_operador_id ON calls (operador_id);
CREATE INDEX idx_calls_created_at ON calls (created_at);

-- +goose Down
DROP TABLE IF EXISTS calls;
DROP TYPE IF EXISTS call_resultado;
