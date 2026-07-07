-- name: CountContactsByEstado :many
SELECT estado, count(*) AS total FROM contacts GROUP BY estado;

-- name: CountContactsUnassigned :one
SELECT count(*) FROM contacts WHERE operador_asignado IS NULL AND estado = 'pendiente';

-- name: CountContactsTotal :one
SELECT count(*) FROM contacts;

-- name: RecentAuditLog :many
SELECT * FROM audit_log ORDER BY created_at DESC LIMIT $1;
