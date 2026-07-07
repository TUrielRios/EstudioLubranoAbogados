package excel

type RowErrorDTO struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type PreviewResponse struct {
	ImportSessionID string        `json:"import_session_id"`
	TotalRows       int           `json:"total_rows"`
	ValidRows       int           `json:"valid_rows"`
	InvalidRows     int           `json:"invalid_rows"`
	DuplicateRows   int           `json:"duplicate_rows"`
	Sample          []ParsedRow   `json:"sample"`
	Errors          []RowErrorDTO `json:"errors"`
}

type ConfirmRequest struct {
	ImportSessionID string `json:"import_session_id" binding:"required"`
}

type ConfirmResponse struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
	Errors   int `json:"errors"`
}
