-- name: CreateContact :one
INSERT INTO contacts (nombre, direccion, localidad, telefono, dni, cliente, observaciones, estado)
VALUES (sqlc.arg(nombre), sqlc.arg(direccion), sqlc.arg(localidad), sqlc.arg(telefono),
        sqlc.narg(dni), sqlc.arg(cliente), sqlc.arg(observaciones), sqlc.arg(estado))
RETURNING *;

-- name: GetContactByID :one
SELECT * FROM contacts WHERE id = $1;

-- name: FindContactByDNI :one
SELECT * FROM contacts WHERE dni = $1;

-- name: ListContacts :many
SELECT * FROM contacts
WHERE (sqlc.narg(estado)::contact_estado IS NULL OR estado = sqlc.narg(estado))
  AND (sqlc.arg(search)::text = '' OR nombre ILIKE '%' || sqlc.arg(search) || '%'
       OR telefono ILIKE '%' || sqlc.arg(search) || '%' OR dni ILIKE '%' || sqlc.arg(search) || '%')
ORDER BY fecha_carga DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountContacts :one
SELECT count(*) FROM contacts
WHERE (sqlc.narg(estado)::contact_estado IS NULL OR estado = sqlc.narg(estado))
  AND (sqlc.arg(search)::text = '' OR nombre ILIKE '%' || sqlc.arg(search) || '%'
       OR telefono ILIKE '%' || sqlc.arg(search) || '%' OR dni ILIKE '%' || sqlc.arg(search) || '%');

-- name: UpdateContact :one
UPDATE contacts
SET nombre = sqlc.arg(nombre), direccion = sqlc.arg(direccion), localidad = sqlc.arg(localidad),
    telefono = sqlc.arg(telefono), dni = sqlc.narg(dni), cliente = sqlc.arg(cliente),
    observaciones = sqlc.arg(observaciones), estado = sqlc.arg(estado)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: AssignContactOperador :exec
UPDATE contacts SET operador_asignado = $2 WHERE id = $1;

-- name: TouchContactAfterCall :exec
UPDATE contacts
SET ultima_llamada = now(), ultima_gestion = now(), estado = $2
WHERE id = $1;

-- name: NextQueuedContact :one
-- Cola inteligente: siguiente contacto pendiente sin operador asignado o
-- asignado al operador que pide, priorizando los cargados hace más tiempo.
SELECT * FROM contacts
WHERE estado = 'pendiente'
  AND (operador_asignado IS NULL OR operador_asignado = $1)
ORDER BY fecha_carga ASC
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: DeleteContact :exec
DELETE FROM contacts WHERE id = $1;
