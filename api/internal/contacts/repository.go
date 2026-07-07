package contacts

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

type CreateParams struct {
	Nombre        string
	Direccion     string
	Localidad     string
	Telefono      string
	DNI           string
	Cliente       string
	Observaciones string
	Estado        string
}

func (r *Repository) Create(ctx context.Context, p CreateParams) (dbgen.Contact, error) {
	return r.q.CreateContact(ctx, dbgen.CreateContactParams{
		Nombre:        p.Nombre,
		Direccion:     pgtype.Text{String: p.Direccion, Valid: p.Direccion != ""},
		Localidad:     pgtype.Text{String: p.Localidad, Valid: p.Localidad != ""},
		Telefono:      p.Telefono,
		Dni:           optionalText(p.DNI),
		Cliente:       pgtype.Text{String: p.Cliente, Valid: p.Cliente != ""},
		Observaciones: pgtype.Text{String: p.Observaciones, Valid: p.Observaciones != ""},
		Estado:        dbgen.ContactEstado(p.Estado),
	})
}

func (r *Repository) GetByID(ctx context.Context, id pgtype.UUID) (dbgen.Contact, error) {
	return r.q.GetContactByID(ctx, id)
}

func (r *Repository) FindByDNI(ctx context.Context, dni string) (dbgen.Contact, error) {
	return r.q.FindContactByDNI(ctx, pgtype.Text{String: dni, Valid: true})
}

type ListParams struct {
	Estado   string
	Search   string
	Page     int
	PageSize int
}

func (r *Repository) List(ctx context.Context, p ListParams) ([]dbgen.Contact, error) {
	limit := int32(p.PageSize)
	offset := int32((p.Page - 1) * p.PageSize)
	return r.q.ListContacts(ctx, dbgen.ListContactsParams{
		Estado:     nullEstado(p.Estado),
		Search:     p.Search,
		PageLimit:  limit,
		PageOffset: offset,
	})
}

func (r *Repository) Count(ctx context.Context, estado, search string) (int64, error) {
	return r.q.CountContacts(ctx, dbgen.CountContactsParams{
		Estado: nullEstado(estado),
		Search: search,
	})
}

func (r *Repository) Update(ctx context.Context, id pgtype.UUID, p CreateParams) (dbgen.Contact, error) {
	return r.q.UpdateContact(ctx, dbgen.UpdateContactParams{
		ID:            id,
		Nombre:        p.Nombre,
		Direccion:     pgtype.Text{String: p.Direccion, Valid: p.Direccion != ""},
		Localidad:     pgtype.Text{String: p.Localidad, Valid: p.Localidad != ""},
		Telefono:      p.Telefono,
		Dni:           optionalText(p.DNI),
		Cliente:       pgtype.Text{String: p.Cliente, Valid: p.Cliente != ""},
		Observaciones: pgtype.Text{String: p.Observaciones, Valid: p.Observaciones != ""},
		Estado:        dbgen.ContactEstado(p.Estado),
	})
}

func (r *Repository) AssignOperador(ctx context.Context, id, operadorID pgtype.UUID) error {
	return r.q.AssignContactOperador(ctx, dbgen.AssignContactOperadorParams{
		ID:               id,
		OperadorAsignado: operadorID,
	})
}

func (r *Repository) TouchAfterCall(ctx context.Context, id pgtype.UUID, estado string) error {
	return r.q.TouchContactAfterCall(ctx, dbgen.TouchContactAfterCallParams{
		ID:     id,
		Estado: dbgen.ContactEstado(estado),
	})
}

func (r *Repository) NextQueued(ctx context.Context, operadorID pgtype.UUID) (dbgen.Contact, error) {
	return r.q.NextQueuedContact(ctx, operadorID)
}

func (r *Repository) Delete(ctx context.Context, id pgtype.UUID) error {
	return r.q.DeleteContact(ctx, id)
}

func optionalText(v string) pgtype.Text {
	return pgtype.Text{String: v, Valid: v != ""}
}

func nullEstado(v string) dbgen.NullContactEstado {
	if v == "" {
		return dbgen.NullContactEstado{Valid: false}
	}
	return dbgen.NullContactEstado{ContactEstado: dbgen.ContactEstado(v), Valid: true}
}
