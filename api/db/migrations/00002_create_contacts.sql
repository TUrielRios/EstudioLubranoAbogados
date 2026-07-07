-- +goose Up
-- estado values are a starting point — adjust to match the firm's real
-- workflow before going live; every value here is referenced by the
-- dashboard's aggregation queries and the call queue's "next contact" pick.
CREATE TYPE contact_estado AS ENUM (
    'pendiente',
    'en_gestion',
    'contactado',
    'no_contactar',
    'cliente'
);

CREATE TABLE contacts (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre              TEXT NOT NULL,
    direccion           TEXT,
    localidad           TEXT,
    telefono            TEXT NOT NULL,
    dni                 TEXT,
    cliente             TEXT,
    observaciones       TEXT,
    estado              contact_estado NOT NULL DEFAULT 'pendiente',
    fecha_carga         TIMESTAMPTZ NOT NULL DEFAULT now(),
    ultima_llamada      TIMESTAMPTZ,
    ultima_gestion      TIMESTAMPTZ,
    operador_asignado   UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Dedupe key: dni when present (partial unique — telefono can legitimately
-- repeat, e.g. a shared household/office number). The excel import pipeline
-- mirrors this same rule when flagging duplicate rows.
CREATE UNIQUE INDEX idx_contacts_dni ON contacts (dni) WHERE dni IS NOT NULL AND dni <> '';

CREATE INDEX idx_contacts_telefono ON contacts (telefono);
CREATE INDEX idx_contacts_estado ON contacts (estado);
CREATE INDEX idx_contacts_operador_asignado ON contacts (operador_asignado);

CREATE TRIGGER trg_contacts_updated_at
    BEFORE UPDATE ON contacts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE IF EXISTS contacts;
DROP TYPE IF EXISTS contact_estado;
