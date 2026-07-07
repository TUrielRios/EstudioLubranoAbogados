package contacts

import (
	"regexp"
	"slices"
	"strings"
)

var phoneDigitsRe = regexp.MustCompile(`\d`)

// RowInput is the minimal shape both the API (CreateContactRequest) and the
// excel import pipeline validate against, so a row imported from a
// spreadsheet is held to exactly the same rules as one created via the API.
type RowInput struct {
	Nombre   string
	Telefono string
	DNI      string
}

// ValidateRow returns one message per failed rule, or nil if the row is
// valid. Required fields per the firm's workflow: nombre + telefono.
// direccion/localidad/dni/cliente/observaciones are optional.
func ValidateRow(row RowInput) []string {
	var errs []string

	if strings.TrimSpace(row.Nombre) == "" {
		errs = append(errs, "nombre es obligatorio")
	}

	telefono := strings.TrimSpace(row.Telefono)
	if telefono == "" {
		errs = append(errs, "telefono es obligatorio")
	} else if len(phoneDigitsRe.FindAllString(telefono, -1)) < 6 {
		errs = append(errs, "telefono no parece un número válido")
	}

	return errs
}

func IsValidEstado(estado string) bool {
	return slices.Contains(ValidEstados, estado)
}
