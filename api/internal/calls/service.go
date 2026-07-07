package calls

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"estudiolubrano/api/internal/contacts"
	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

type Service struct {
	repo         *Repository
	contactsRepo *contacts.Repository
}

func NewService(repo *Repository, contactsRepo *contacts.Repository) *Service {
	return &Service{repo: repo, contactsRepo: contactsRepo}
}

// Next picks the next queued contact for the given operator and opens a
// call record for it. This is the entire "cola inteligente" from the
// operator's point of view: no searching, one button.
func (s *Service) Next(ctx context.Context, operadorID string) (NextContactResponse, error) {
	oid, err := idutil.ParseUUID(operadorID)
	if err != nil {
		return NextContactResponse{}, httpx.BadRequest("Operador inválido", err)
	}

	contact, err := s.contactsRepo.NextQueued(ctx, oid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NextContactResponse{}, httpx.NotFound("No hay contactos pendientes en la cola")
		}
		return NextContactResponse{}, httpx.Internal("Error al buscar el siguiente contacto", err)
	}

	call, err := s.repo.Create(ctx, contact.ID, oid)
	if err != nil {
		return NextContactResponse{}, httpx.Internal("Error al iniciar la llamada", err)
	}

	resp := NextContactResponse{CallID: idutil.ToString(call.ID)}
	resp.Contact.ID = idutil.ToString(contact.ID)
	resp.Contact.Nombre = contact.Nombre
	resp.Contact.Telefono = contact.Telefono
	resp.Contact.Direccion = contact.Direccion.String
	resp.Contact.DNI = contact.Dni.String
	resp.Contact.Cliente = contact.Cliente.String
	resp.Contact.Observaciones = contact.Observaciones.String
	return resp, nil
}

// Finish records the call outcome and updates the contact's estado/last-call
// timestamps accordingly, in one step so the operator never has to update
// the contact separately.
func (s *Service) Finish(ctx context.Context, callID string, req FinishCallRequest) error {
	if !slices.Contains(ValidResultados, req.Resultado) {
		return httpx.BadRequest("Resultado de llamada inválido", nil)
	}

	cid, err := idutil.ParseUUID(callID)
	if err != nil {
		return httpx.BadRequest("ID de llamada inválido", err)
	}

	call, err := s.repo.Finish(ctx, cid, req.Resultado, req.Observaciones, req.DuracionSeg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("Llamada no encontrada")
		}
		return httpx.Internal("Error al finalizar la llamada", err)
	}

	nextEstado, ok := resultadoToEstado[req.Resultado]
	if !ok {
		nextEstado = "pendiente"
	}

	if err := s.contactsRepo.TouchAfterCall(ctx, call.ContactID, nextEstado); err != nil {
		return httpx.Internal("Error al actualizar el contacto", err)
	}

	return nil
}

func (s *Service) History(ctx context.Context, contactID string) ([]Call, error) {
	cid, err := idutil.ParseUUID(contactID)
	if err != nil {
		return nil, httpx.BadRequest("ID de contacto inválido", err)
	}

	rows, err := s.repo.ListByContact(ctx, cid)
	if err != nil {
		return nil, httpx.Internal("Error al obtener historial", err)
	}

	calls := make([]Call, 0, len(rows))
	for _, row := range rows {
		call := Call{
			ID:            idutil.ToString(row.ID),
			ContactID:     idutil.ToString(row.ContactID),
			Resultado:     string(row.Resultado.CallResultado),
			Observaciones: row.Observaciones.String,
			StartedAt:     row.StartedAt.Time,
		}
		if row.OperadorID.Valid {
			call.OperadorID = idutil.ToString(row.OperadorID)
		}
		if row.DuracionSeg.Valid {
			call.DuracionSeg = &row.DuracionSeg.Int32
		}
		if row.EndedAt.Valid {
			t := row.EndedAt.Time
			call.EndedAt = &t
		}
		calls = append(calls, call)
	}
	return calls, nil
}
