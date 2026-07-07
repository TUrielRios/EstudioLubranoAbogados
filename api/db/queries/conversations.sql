-- name: GetConversationByChannelExternal :one
SELECT * FROM conversations WHERE channel = $1 AND external_id = $2;

-- name: CreateConversation :one
INSERT INTO conversations (channel, external_id)
VALUES ($1, $2)
RETURNING *;

-- name: GetConversationByID :one
SELECT * FROM conversations WHERE id = $1;

-- name: ListConversations :many
SELECT * FROM conversations
WHERE (sqlc.narg(status)::conversation_status IS NULL OR status = sqlc.narg(status))
ORDER BY updated_at DESC
LIMIT $1 OFFSET $2;

-- name: SetConversationStatus :exec
UPDATE conversations SET status = $2 WHERE id = $1;

-- name: LinkConversationContact :exec
UPDATE conversations SET contact_id = $2 WHERE id = $1;

-- name: CreateMessage :one
INSERT INTO messages (conversation_id, role, content, tool_metadata)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListMessagesByConversation :many
SELECT * FROM messages WHERE conversation_id = $1 ORDER BY created_at ASC;

-- name: ListRecentMessagesByConversation :many
-- Used to build the LLM context window without loading a conversation's
-- entire history — newest N, returned oldest-first by the caller.
SELECT * FROM messages WHERE conversation_id = $1 ORDER BY created_at DESC LIMIT $2;
