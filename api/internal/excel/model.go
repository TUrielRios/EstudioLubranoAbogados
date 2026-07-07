// Package excel implements the contacts Excel import pipeline: upload,
// preview (validate + detect duplicates without touching the DB), and
// confirm (persist the valid rows). Parsed rows are held in Redis between
// preview and confirm instead of a temp DB table, since they're short-lived
// and disposable if the user never confirms.
package excel

// ParsedRow is what gets cached in Redis for the lifetime of an import
// session (preview -> confirm).
type ParsedRow struct {
	RowNumber     int      `json:"row_number"`
	Nombre        string   `json:"nombre"`
	Direccion     string   `json:"direccion"`
	Localidad     string   `json:"localidad"`
	Telefono      string   `json:"telefono"`
	DNI           string   `json:"dni"`
	Cliente       string   `json:"cliente"`
	Observaciones string   `json:"observaciones"`
	Errors        []string `json:"errors,omitempty"`
	Duplicate     bool     `json:"duplicate,omitempty"`
	DuplicateWhy  string   `json:"duplicate_why,omitempty"`
}

func (r ParsedRow) Importable() bool {
	return len(r.Errors) == 0 && !r.Duplicate
}
