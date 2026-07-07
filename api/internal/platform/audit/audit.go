// Package audit provides a shared way for any module to write an audit_log
// entry (logins, imports, admin actions) without each module reimplementing
// the same insert.
package audit

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"estudiolubrano/api/internal/platform/dbgen"
)

type Recorder struct {
	q *dbgen.Queries
}

func NewRecorder(pool *pgxpool.Pool) *Recorder {
	return &Recorder{q: dbgen.New(pool)}
}

// Log writes one audit entry. userID may be the zero pgtype.UUID (invalid)
// for system-initiated actions; metadata is marshaled to JSON as-is.
func (r *Recorder) Log(ctx context.Context, userID pgtype.UUID, action, entityType, entityID string, metadata any) error {
	raw, err := json.Marshal(metadata)
	if err != nil {
		raw = []byte("{}")
	}
	return r.q.CreateAuditLog(ctx, dbgen.CreateAuditLogParams{
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   pgtype.Text{String: entityID, Valid: entityID != ""},
		Metadata:   raw,
	})
}
