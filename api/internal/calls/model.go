// Package calls owns the call queue and call history. It depends on
// contacts.Repository directly (NextQueued, TouchAfterCall) rather than
// duplicating contact-picking logic — an intentional cross-module read/write
// allowed in this modular monolith. Telephony integration (actually placing
// the call, recording) goes through internal/telephony.CallProvider once a
// real VoIP provider is wired in; for now calls are tracked without audio.
package calls

import "time"

type Call struct {
	ID            string     `json:"id"`
	ContactID     string     `json:"contact_id"`
	OperadorID    string     `json:"operador_id,omitempty"`
	Resultado     string     `json:"resultado,omitempty"`
	Observaciones string     `json:"observaciones,omitempty"`
	DuracionSeg   *int32     `json:"duracion_seg,omitempty"`
	StartedAt     time.Time  `json:"started_at"`
	EndedAt       *time.Time `json:"ended_at,omitempty"`
}

var ValidResultados = []string{"exitosa", "no_contestada", "ocupado", "numero_erroneo", "reagendar", "no_interesado"}

// resultadoToEstado maps a call outcome to the contact's next estado —
// keeps that business rule in one place instead of scattering it across
// handlers.
var resultadoToEstado = map[string]string{
	"exitosa":        "contactado",
	"no_contestada":  "pendiente",
	"ocupado":        "pendiente",
	"numero_erroneo": "no_contactar",
	"reagendar":      "pendiente",
	"no_interesado":  "no_contactar",
}
