package contacts

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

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

func (s *Service) Create(ctx context.Context, req CreateContactRequest) (Contact, error) {
	if errs := ValidateRow(RowInput{Nombre: req.Nombre, Telefono: req.Telefono, DNI: req.DNI}); len(errs) > 0 {
		return Contact{}, httpx.BadRequest(strings.Join(errs, "; "), nil)
	}

	if dni := strings.TrimSpace(req.DNI); dni != "" {
		if _, err := s.repo.FindByDNI(ctx, dni); err == nil {
			return Contact{}, httpx.Conflict("Ya existe un contacto con ese DNI", nil)
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return Contact{}, httpx.Internal("Error al verificar DNI", err)
		}
	}

	created, err := s.repo.Create(ctx, CreateParams{
		Nombre: req.Nombre, Direccion: req.Direccion, Localidad: req.Localidad,
		Telefono: req.Telefono, DNI: req.DNI, Cliente: req.Cliente,
		Observaciones: req.Observaciones, Estado: "pendiente",
	})
	if err != nil {
		return Contact{}, httpx.Internal("Error al crear contacto", err)
	}

	return toContact(created), nil
}

func (s *Service) List(ctx context.Context, q ListContactsQuery) (ListContactsResponse, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 200 {
		q.PageSize = 20
	}
	if q.Estado != "" && !IsValidEstado(q.Estado) {
		return ListContactsResponse{}, httpx.BadRequest("Estado inválido", nil)
	}

	rows, err := s.repo.List(ctx, ListParams{Estado: q.Estado, Search: q.Search, Page: q.Page, PageSize: q.PageSize})
	if err != nil {
		return ListContactsResponse{}, httpx.Internal("Error al listar contactos", err)
	}

	total, err := s.repo.Count(ctx, q.Estado, q.Search)
	if err != nil {
		return ListContactsResponse{}, httpx.Internal("Error al contar contactos", err)
	}

	items := make([]Contact, 0, len(rows))
	for _, row := range rows {
		items = append(items, toContact(row))
	}

	return ListContactsResponse{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) Get(ctx context.Context, id string) (Contact, error) {
	uid, err := idutil.ParseUUID(id)
	if err != nil {
		return Contact{}, httpx.BadRequest("ID inválido", err)
	}
	row, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Contact{}, httpx.NotFound("Contacto no encontrado")
		}
		return Contact{}, httpx.Internal("Error al buscar contacto", err)
	}
	return toContact(row), nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateContactRequest) (Contact, error) {
	if errs := ValidateRow(RowInput{Nombre: req.Nombre, Telefono: req.Telefono, DNI: req.DNI}); len(errs) > 0 {
		return Contact{}, httpx.BadRequest(strings.Join(errs, "; "), nil)
	}
	if !IsValidEstado(req.Estado) {
		return Contact{}, httpx.BadRequest("Estado inválido", nil)
	}

	uid, err := idutil.ParseUUID(id)
	if err != nil {
		return Contact{}, httpx.BadRequest("ID inválido", err)
	}

	updated, err := s.repo.Update(ctx, uid, CreateParams{
		Nombre: req.Nombre, Direccion: req.Direccion, Localidad: req.Localidad,
		Telefono: req.Telefono, DNI: req.DNI, Cliente: req.Cliente,
		Observaciones: req.Observaciones, Estado: req.Estado,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Contact{}, httpx.NotFound("Contacto no encontrado")
		}
		return Contact{}, httpx.Internal("Error al actualizar contacto", err)
	}

	return toContact(updated), nil
}

func (s *Service) AssignOperador(ctx context.Context, contactID, operadorID string) error {
	cid, err := idutil.ParseUUID(contactID)
	if err != nil {
		return httpx.BadRequest("ID de contacto inválido", err)
	}
	oid, err := idutil.ParseUUID(operadorID)
	if err != nil {
		return httpx.BadRequest("ID de operador inválido", err)
	}
	if err := s.repo.AssignOperador(ctx, cid, oid); err != nil {
		return httpx.Internal("Error al asignar operador", err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	uid, err := idutil.ParseUUID(id)
	if err != nil {
		return httpx.BadRequest("ID inválido", err)
	}
	if err := s.repo.Delete(ctx, uid); err != nil {
		return httpx.Internal("Error al eliminar contacto", err)
	}
	return nil
}

func toContact(row dbgen.Contact) Contact {
	c := Contact{
		ID:            idutil.ToString(row.ID),
		Nombre:        row.Nombre,
		Direccion:     row.Direccion.String,
		Localidad:     row.Localidad.String,
		Telefono:      row.Telefono,
		DNI:           row.Dni.String,
		Cliente:       row.Cliente.String,
		Observaciones: row.Observaciones.String,
		Estado:        string(row.Estado),
		FechaCarga:    row.FechaCarga.Time,
	}
	if row.UltimaLlamada.Valid {
		t := row.UltimaLlamada.Time
		c.UltimaLlamada = &t
	}
	if row.UltimaGestion.Valid {
		t := row.UltimaGestion.Time
		c.UltimaGestion = &t
	}
	if row.OperadorAsignado.Valid {
		s := idutil.ToString(row.OperadorAsignado)
		c.OperadorAsignado = &s
	}
	return c
}
