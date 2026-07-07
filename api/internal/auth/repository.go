package auth

import (
	"context"
	"time"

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

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (dbgen.User, error) {
	return r.q.GetUserByEmail(ctx, email)
}

func (r *Repository) GetUserByID(ctx context.Context, id pgtype.UUID) (dbgen.User, error) {
	return r.q.GetUserByID(ctx, id)
}

func (r *Repository) UpdateUserPassword(ctx context.Context, id pgtype.UUID, passwordHash string) error {
	return r.q.UpdateUserPassword(ctx, dbgen.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
	})
}

func (r *Repository) CreatePasswordResetToken(ctx context.Context, userID pgtype.UUID, tokenHash string, expiresAt time.Time) (dbgen.PasswordResetToken, error) {
	return r.q.CreatePasswordResetToken(ctx, dbgen.CreatePasswordResetTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
}

func (r *Repository) GetPasswordResetToken(ctx context.Context, tokenHash string) (dbgen.PasswordResetToken, error) {
	return r.q.GetPasswordResetToken(ctx, tokenHash)
}

func (r *Repository) MarkPasswordResetTokenUsed(ctx context.Context, id pgtype.UUID) error {
	return r.q.MarkPasswordResetTokenUsed(ctx, id)
}
