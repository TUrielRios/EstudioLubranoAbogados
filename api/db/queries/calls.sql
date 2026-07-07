-- name: CreateCall :one
INSERT INTO calls (contact_id, operador_id, started_at)
VALUES ($1, $2, now())
RETURNING *;

-- name: FinishCall :one
UPDATE calls
SET resultado = $2, observaciones = $3, duracion_seg = $4, ended_at = now()
WHERE id = $1
RETURNING *;

-- name: ListCallsByContact :many
SELECT * FROM calls WHERE contact_id = $1 ORDER BY created_at DESC;

-- name: CountCallsToday :one
SELECT count(*) FROM calls WHERE created_at >= date_trunc('day', now());

-- name: CountCallsTodayByResultado :one
SELECT count(*) FROM calls
WHERE created_at >= date_trunc('day', now()) AND resultado = $1;

-- name: CountCallsTodayByOperador :many
SELECT operador_id, count(*) AS total
FROM calls
WHERE created_at >= date_trunc('day', now()) AND operador_id IS NOT NULL
GROUP BY operador_id;
