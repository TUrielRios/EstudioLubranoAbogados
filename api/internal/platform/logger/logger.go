// Package logger configures the application's structured logger (slog).
package logger

import (
	"log/slog"
	"os"
)

// New builds a JSON structured logger. JSON output keeps log lines
// consistent and machine-parseable across local Docker logs and any future
// log aggregation.
func New(env string) *slog.Logger {
	level := slog.LevelInfo
	if env == "development" {
		level = slog.LevelDebug
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})

	return slog.New(handler)
}
