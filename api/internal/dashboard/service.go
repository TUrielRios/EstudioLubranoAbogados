package dashboard

import (
	"context"
	"time"

	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Summary(ctx context.Context) (Summary, error) {
	callsToday, err := s.repo.CallsToday(ctx)
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar llamadas de hoy", err)
	}

	exitosas, err := s.repo.CallsTodayByResultado(ctx, "exitosa")
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar llamadas exitosas", err)
	}

	noContestadas, err := s.repo.CallsTodayByResultado(ctx, "no_contestada")
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar llamadas no contestadas", err)
	}

	byEstado, err := s.repo.ContactsByEstado(ctx)
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar contactos por estado", err)
	}
	var pendientes int64
	for _, row := range byEstado {
		if string(row.Estado) == "pendiente" {
			pendientes = row.Total
		}
	}

	sinAsignar, err := s.repo.ContactsUnassigned(ctx)
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar contactos sin asignar", err)
	}

	total, err := s.repo.ContactsTotal(ctx)
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar contactos", err)
	}

	operadores, err := s.repo.ActiveOperadores(ctx)
	if err != nil {
		return Summary{}, httpx.Internal("Error al listar operadores activos", err)
	}

	byOperador, err := s.repo.CallsTodayByOperador(ctx)
	if err != nil {
		return Summary{}, httpx.Internal("Error al contar llamadas por operador", err)
	}
	callsByOperadorID := make(map[string]int64, len(byOperador))
	for _, row := range byOperador {
		if row.OperadorID.Valid {
			callsByOperadorID[idutil.ToString(row.OperadorID)] = row.Total
		}
	}

	porOperador := make([]OperadorSummary, 0, len(operadores))
	for _, op := range operadores {
		id := idutil.ToString(op.ID)
		porOperador = append(porOperador, OperadorSummary{
			OperadorID:  id,
			Nombre:      op.Nombre,
			LlamadasHoy: callsByOperadorID[id],
		})
	}

	recent, err := s.repo.RecentActivity(ctx, 20)
	if err != nil {
		return Summary{}, httpx.Internal("Error al obtener actividad reciente", err)
	}
	actividad := make([]ActivityItem, 0, len(recent))
	for _, a := range recent {
		actividad = append(actividad, ActivityItem{
			Action:     a.Action,
			EntityType: a.EntityType,
			CreatedAt:  a.CreatedAt.Time.Format(time.RFC3339),
		})
	}

	return Summary{
		LlamadasHoy:           callsToday,
		LlamadasExitosasHoy:   exitosas,
		LlamadasNoContestadas: noContestadas,
		ContactosPendientes:   pendientes,
		ContactosSinAsignar:   sinAsignar,
		ContactosTotal:        total,
		OperadoresActivos:     len(operadores),
		PorOperador:           porOperador,
		ActividadReciente:     actividad,
	}, nil
}
