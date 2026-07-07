package excel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/xuri/excelize/v2"

	"estudiolubrano/api/internal/contacts"
	"estudiolubrano/api/internal/platform/httpx"
)

const (
	redisKeyPrefix = "contacts_import:"
	sessionTTL     = 15 * time.Minute
)

// Expected column headers (case-insensitive, accent-insensitive isn't
// handled yet — TODO if real files come in with accented headers).
var columnAliases = map[string][]string{
	"nombre":        {"nombre"},
	"direccion":     {"direccion", "dirección"},
	"localidad":     {"localidad"},
	"telefono":      {"telefono", "teléfono"},
	"observaciones": {"observaciones"},
	"dni":           {"dni"},
	"cliente":       {"cliente"},
}

type Service struct {
	repo  *Repository
	redis *redis.Client
}

func NewService(repo *Repository, redisClient *redis.Client) *Service {
	return &Service{repo: repo, redis: redisClient}
}

// Preview parses the uploaded file, validates every row, flags duplicates
// (within the file and against the DB by DNI), caches the parsed rows in
// Redis, and returns a summary + a sample for the frontend to render before
// the user confirms.
func (s *Service) Preview(ctx context.Context, fileBytes []byte) (PreviewResponse, error) {
	f, err := excelize.OpenReader(bytes.NewReader(fileBytes))
	if err != nil {
		return PreviewResponse{}, httpx.BadRequest("No se pudo leer el archivo Excel", err)
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	rawRows, err := f.GetRows(sheet)
	if err != nil {
		return PreviewResponse{}, httpx.BadRequest("No se pudo leer la hoja del archivo", err)
	}
	if len(rawRows) < 2 {
		return PreviewResponse{}, httpx.BadRequest("El archivo no tiene filas de datos", nil)
	}

	colIndex := mapColumns(rawRows[0])
	if _, ok := colIndex["nombre"]; !ok {
		return PreviewResponse{}, httpx.BadRequest("El archivo no tiene una columna 'Nombre'", nil)
	}
	if _, ok := colIndex["telefono"]; !ok {
		return PreviewResponse{}, httpx.BadRequest("El archivo no tiene una columna 'Teléfono'", nil)
	}

	seenDNI := make(map[string]int) // dni -> first row number seen in this file
	rows := make([]ParsedRow, 0, len(rawRows)-1)

	for i, raw := range rawRows[1:] {
		rowNum := i + 2 // 1-indexed + header row
		row := ParsedRow{
			RowNumber:     rowNum,
			Nombre:        cell(raw, colIndex, "nombre"),
			Direccion:     cell(raw, colIndex, "direccion"),
			Localidad:     cell(raw, colIndex, "localidad"),
			Telefono:      cell(raw, colIndex, "telefono"),
			DNI:           cell(raw, colIndex, "dni"),
			Cliente:       cell(raw, colIndex, "cliente"),
			Observaciones: cell(raw, colIndex, "observaciones"),
		}

		// Skip fully blank rows (common trailing rows in exported sheets).
		if row.Nombre == "" && row.Telefono == "" && row.DNI == "" {
			continue
		}

		row.Errors = contacts.ValidateRow(contacts.RowInput{Nombre: row.Nombre, Telefono: row.Telefono, DNI: row.DNI})

		if row.DNI != "" {
			if firstRow, dup := seenDNI[row.DNI]; dup {
				row.Duplicate = true
				row.DuplicateWhy = fmt.Sprintf("DNI duplicado con la fila %d del archivo", firstRow)
			} else {
				seenDNI[row.DNI] = rowNum
				if _, err := s.repo.FindContactByDNI(ctx, row.DNI); err == nil {
					row.Duplicate = true
					row.DuplicateWhy = "Ya existe un contacto con ese DNI en el sistema"
				} else if !errors.Is(err, pgx.ErrNoRows) {
					return PreviewResponse{}, httpx.Internal("Error al verificar duplicados", err)
				}
			}
		}

		rows = append(rows, row)
	}

	sessionID := uuid.NewString()
	if err := s.cacheRows(ctx, sessionID, rows); err != nil {
		return PreviewResponse{}, httpx.Internal("Error al guardar la vista previa", err)
	}

	return buildPreviewResponse(sessionID, rows), nil
}

// Confirm re-reads the cached rows for the session and inserts every
// importable one (valid and not flagged as duplicate) inside a single
// transaction.
func (s *Service) Confirm(ctx context.Context, sessionID string) (ConfirmResponse, error) {
	rows, err := s.readCachedRows(ctx, sessionID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ConfirmResponse{}, httpx.BadRequest("La sesión de importación expiró, volvé a subir el archivo", nil)
		}
		return ConfirmResponse{}, httpx.Internal("Error al leer la vista previa", err)
	}

	var toInsert []ParsedRow
	skipped, invalid := 0, 0
	for _, row := range rows {
		switch {
		case len(row.Errors) > 0:
			invalid++
		case row.Duplicate:
			skipped++
		default:
			toInsert = append(toInsert, row)
		}
	}

	imported, err := s.repo.BulkInsert(ctx, toInsert)
	if err != nil {
		return ConfirmResponse{}, httpx.Internal("Error al importar contactos", err)
	}

	s.redis.Del(ctx, redisKeyPrefix+sessionID)

	return ConfirmResponse{Imported: imported, Skipped: skipped, Errors: invalid}, nil
}

func (s *Service) cacheRows(ctx context.Context, sessionID string, rows []ParsedRow) error {
	raw, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	return s.redis.Set(ctx, redisKeyPrefix+sessionID, raw, sessionTTL).Err()
}

func (s *Service) readCachedRows(ctx context.Context, sessionID string) ([]ParsedRow, error) {
	raw, err := s.redis.Get(ctx, redisKeyPrefix+sessionID).Bytes()
	if err != nil {
		return nil, err
	}
	var rows []ParsedRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func buildPreviewResponse(sessionID string, rows []ParsedRow) PreviewResponse {
	resp := PreviewResponse{ImportSessionID: sessionID, TotalRows: len(rows)}

	for _, row := range rows {
		switch {
		case len(row.Errors) > 0:
			resp.InvalidRows++
			resp.Errors = append(resp.Errors, RowErrorDTO{Row: row.RowNumber, Message: strings.Join(row.Errors, "; ")})
		case row.Duplicate:
			resp.DuplicateRows++
		default:
			resp.ValidRows++
		}
	}

	sampleSize := 10
	if len(rows) < sampleSize {
		sampleSize = len(rows)
	}
	resp.Sample = rows[:sampleSize]

	return resp
}

func mapColumns(header []string) map[string]int {
	idx := make(map[string]int)
	for i, raw := range header {
		normalized := strings.ToLower(strings.TrimSpace(raw))
		for field, aliases := range columnAliases {
			for _, alias := range aliases {
				if normalized == alias {
					idx[field] = i
				}
			}
		}
	}
	return idx
}

func cell(row []string, colIndex map[string]int, field string) string {
	i, ok := colIndex[field]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}
