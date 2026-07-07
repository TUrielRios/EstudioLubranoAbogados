// Package contacts manages the contact list: CRUD, search/filter, and the
// data feeding both the excel import pipeline and the call queue.
package contacts

import "time"

type Contact struct {
	ID               string     `json:"id"`
	Nombre           string     `json:"nombre"`
	Direccion        string     `json:"direccion,omitempty"`
	Localidad        string     `json:"localidad,omitempty"`
	Telefono         string     `json:"telefono"`
	DNI              string     `json:"dni,omitempty"`
	Cliente          string     `json:"cliente,omitempty"`
	Observaciones    string     `json:"observaciones,omitempty"`
	Estado           string     `json:"estado"`
	FechaCarga       time.Time  `json:"fecha_carga"`
	UltimaLlamada    *time.Time `json:"ultima_llamada,omitempty"`
	UltimaGestion    *time.Time `json:"ultima_gestion,omitempty"`
	OperadorAsignado *string    `json:"operador_asignado,omitempty"`
}

// Estados válidos — usados tanto por la validación de API como por el
// import de Excel para que ambas vías compartan las mismas reglas.
var ValidEstados = []string{"pendiente", "en_gestion", "contactado", "no_contactar", "cliente"}
