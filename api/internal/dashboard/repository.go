package dashboard

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"estudiolubrano/api/internal/platform/dbgen"
)

type Repository struct {
	q *dbgen.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{q: dbgen.New(pool)}
}

func (r *Repository) ContactsByEstado(ctx context.Context) ([]dbgen.CountContactsByEstadoRow, error) {
	return r.q.CountContactsByEstado(ctx)
}

func (r *Repository) ContactsUnassigned(ctx context.Context) (int64, error) {
	return r.q.CountContactsUnassigned(ctx)
}

func (r *Repository) ContactsTotal(ctx context.Context) (int64, error) {
	return r.q.CountContactsTotal(ctx)
}

func (r *Repository) CallsToday(ctx context.Context) (int64, error) {
	return r.q.CountCallsToday(ctx)
}

func (r *Repository) CallsTodayByResultado(ctx context.Context, resultado string) (int64, error) {
	return r.q.CountCallsTodayByResultado(ctx, dbgen.NullCallResultado{CallResultado: dbgen.CallResultado(resultado), Valid: true})
}

func (r *Repository) CallsTodayByOperador(ctx context.Context) ([]dbgen.CountCallsTodayByOperadorRow, error) {
	return r.q.CountCallsTodayByOperador(ctx)
}

func (r *Repository) ActiveOperadores(ctx context.Context) ([]dbgen.User, error) {
	return r.q.ListActiveOperadores(ctx)
}

func (r *Repository) RecentActivity(ctx context.Context, limit int32) ([]dbgen.AuditLog, error) {
	return r.q.RecentAuditLog(ctx, limit)
}
