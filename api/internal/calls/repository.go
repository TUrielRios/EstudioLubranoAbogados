package calls

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"estudiolubrano/api/internal/platform/dbgen"
)

type Repository struct {
	q *dbgen.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{q: dbgen.New(pool)}
}

func (r *Repository) Create(ctx context.Context, contactID, operadorID pgtype.UUID) (dbgen.Call, error) {
	return r.q.CreateCall(ctx, dbgen.CreateCallParams{
		ContactID:  contactID,
		OperadorID: operadorID,
	})
}

func (r *Repository) Finish(ctx context.Context, id pgtype.UUID, resultado, observaciones string, duracionSeg int32) (dbgen.Call, error) {
	return r.q.FinishCall(ctx, dbgen.FinishCallParams{
		ID:            id,
		Resultado:     dbgen.NullCallResultado{CallResultado: dbgen.CallResultado(resultado), Valid: true},
		Observaciones: pgtype.Text{String: observaciones, Valid: observaciones != ""},
		DuracionSeg:   pgtype.Int4{Int32: duracionSeg, Valid: duracionSeg > 0},
	})
}

func (r *Repository) ListByContact(ctx context.Context, contactID pgtype.UUID) ([]dbgen.Call, error) {
	return r.q.ListCallsByContact(ctx, contactID)
}
