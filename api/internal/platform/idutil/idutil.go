// Package idutil converts between string UUIDs (used at the HTTP/JWT
// boundary) and pgtype.UUID (used by sqlc-generated repository code).
// Shared here because auth, users, and contacts all need the same
// conversion.
package idutil

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func ParseUUID(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := id.Scan(s)
	return id, err
}

func ToString(id pgtype.UUID) string {
	return uuid.UUID(id.Bytes).String()
}
