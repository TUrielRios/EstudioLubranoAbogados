-- +goose Up
CREATE TYPE conversation_channel AS ENUM ('whatsapp', 'instagram');
CREATE TYPE conversation_status AS ENUM ('active', 'escalated', 'closed');
CREATE TYPE message_role AS ENUM ('user', 'assistant', 'system');

CREATE TABLE conversations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel       conversation_channel NOT NULL,
    -- Phone number (WhatsApp) or IG-scoped user id (Instagram) — the
    -- identifier Meta uses to address this person on that channel.
    external_id   TEXT NOT NULL,
    contact_id    UUID REFERENCES contacts(id) ON DELETE SET NULL,
    status        conversation_status NOT NULL DEFAULT 'active',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One active/escalated conversation per person per channel — new inbound
-- messages append to the existing thread instead of starting a duplicate.
CREATE UNIQUE INDEX idx_conversations_channel_external ON conversations (channel, external_id);
CREATE INDEX idx_conversations_status ON conversations (status);

CREATE TRIGGER trg_conversations_updated_at
    BEFORE UPDATE ON conversations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role            message_role NOT NULL,
    content         TEXT NOT NULL,
    -- Set when this message triggered/resulted from a tool call (e.g.
    -- schedule_meeting, escalate_to_human) — kept as free-form JSON so the
    -- shape can evolve without another migration.
    tool_metadata   JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_messages_conversation_id ON messages (conversation_id, created_at);

-- +goose Down
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
DROP TYPE IF EXISTS message_role;
DROP TYPE IF EXISTS conversation_status;
DROP TYPE IF EXISTS conversation_channel;
