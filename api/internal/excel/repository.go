package excel

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"estudiolubrano/api/internal/platform/dbgen"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) FindContactByDNI(ctx context.Context, dni string) (dbgen.Contact, error) {
	q := dbgen.New(r.pool)
	return q.FindContactByDNI(ctx, pgtype.Text{String: dni, Valid: true})
}

// BulkInsert persists every importable row inside a single transaction — if
// any insert fails, the whole batch rolls back rather than leaving a partial
// import.
func (r *Repository) BulkInsert(ctx context.Context, rows []ParsedRow) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	q := dbgen.New(tx)
	inserted := 0
	for _, row := range rows {
		_, err := q.CreateContact(ctx, dbgen.CreateContactParams{
			Nombre:        row.Nombre,
			Direccion:     pgtype.Text{String: row.Direccion, Valid: row.Direccion != ""},
			Localidad:     pgtype.Text{String: row.Localidad, Valid: row.Localidad != ""},
			Telefono:      row.Telefono,
			Dni:           pgtype.Text{String: row.DNI, Valid: row.DNI != ""},
			Cliente:       pgtype.Text{String: row.Cliente, Valid: row.Cliente != ""},
			Observaciones: pgtype.Text{String: row.Observaciones, Valid: row.Observaciones != ""},
			Estado:        dbgen.ContactEstado("pendiente"),
		})
		if err != nil {
			return 0, err
		}
		inserted++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return inserted, nil
}
