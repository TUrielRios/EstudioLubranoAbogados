package users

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

func (r *Repository) Create(ctx context.Context, nombre, email, passwordHash, role string) (dbgen.User, error) {
	return r.q.CreateUser(ctx, dbgen.CreateUserParams{
		Nombre:       nombre,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         dbgen.UserRole(role),
	})
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (dbgen.User, error) {
	return r.q.GetUserByEmail(ctx, email)
}

func (r *Repository) List(ctx context.Context) ([]dbgen.User, error) {
	return r.q.ListUsers(ctx)
}

func (r *Repository) ListActiveOperadores(ctx context.Context) ([]dbgen.User, error) {
	return r.q.ListActiveOperadores(ctx)
}

func (r *Repository) Update(ctx context.Context, id pgtype.UUID, nombre, email, role string, activo bool) (dbgen.User, error) {
	return r.q.UpdateUser(ctx, dbgen.UpdateUserParams{
		ID:     id,
		Nombre: nombre,
		Email:  email,
		Role:   dbgen.UserRole(role),
		Activo: activo,
	})
}

func (r *Repository) Deactivate(ctx context.Context, id pgtype.UUID) error {
	return r.q.DeactivateUser(ctx, id)
}
