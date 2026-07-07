// Package dashboard aggregates read-only summary data (calls today,
// contacts pending, operators active, recent activity) from contacts, calls,
// users, and audit_log. It queries those tables directly rather than
// through other modules' services — a dashboard is inherently cross-cutting.
package dashboard

type OperadorSummary struct {
	OperadorID  string `json:"operador_id"`
	Nombre      string `json:"nombre"`
	LlamadasHoy int64  `json:"llamadas_hoy"`
}

type ActivityItem struct {
	Action     string `json:"action"`
	EntityType string `json:"entity_type"`
	CreatedAt  string `json:"created_at"`
}

type Summary struct {
	LlamadasHoy           int64             `json:"llamadas_hoy"`
	LlamadasExitosasHoy   int64             `json:"llamadas_exitosas_hoy"`
	LlamadasNoContestadas int64             `json:"llamadas_no_contestadas_hoy"`
	ContactosPendientes   int64             `json:"contactos_pendientes"`
	ContactosSinAsignar   int64             `json:"contactos_sin_asignar"`
	ContactosTotal        int64             `json:"contactos_total"`
	OperadoresActivos     int               `json:"operadores_activos"`
	PorOperador           []OperadorSummary `json:"por_operador"`
	ActividadReciente     []ActivityItem    `json:"actividad_reciente"`
}
