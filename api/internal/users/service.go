package users

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"estudiolubrano/api/internal/platform/dbgen"
	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateUserRequest) (User, error) {
	if _, err := s.repo.GetByEmail(ctx, req.Email); err == nil {
		return User{}, httpx.Conflict("Ya existe un usuario con ese email", nil)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return User{}, httpx.Internal("Error al verificar email", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, httpx.Internal("Error al procesar contraseña", err)
	}

	created, err := s.repo.Create(ctx, req.Nombre, req.Email, string(hash), req.Role)
	if err != nil {
		return User{}, httpx.Internal("Error al crear usuario", err)
	}

	return toUser(created), nil
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	rows, err := s.repo.List(ctx)
	if err != nil {
		return nil, httpx.Internal("Error al listar usuarios", err)
	}

	users := make([]User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toUser(row))
	}
	return users, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateUserRequest) (User, error) {
	uid, err := idutil.ParseUUID(id)
	if err != nil {
		return User{}, httpx.BadRequest("ID inválido", err)
	}

	updated, err := s.repo.Update(ctx, uid, req.Nombre, req.Email, req.Role, req.Activo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, httpx.NotFound("Usuario no encontrado")
		}
		return User{}, httpx.Internal("Error al actualizar usuario", err)
	}

	return toUser(updated), nil
}

func (s *Service) Deactivate(ctx context.Context, id string) error {
	uid, err := idutil.ParseUUID(id)
	if err != nil {
		return httpx.BadRequest("ID inválido", err)
	}
	if err := s.repo.Deactivate(ctx, uid); err != nil {
		return httpx.Internal("Error al deshabilitar usuario", err)
	}
	return nil
}

func toUser(row dbgen.User) User {
	return User{
		ID:        idutil.ToString(row.ID),
		Nombre:    row.Nombre,
		Email:     row.Email,
		Role:      string(row.Role),
		Activo:    row.Activo,
		CreatedAt: row.CreatedAt.Time,
	}
}
