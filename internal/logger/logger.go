// Package logger configures the global slog logger
package logger

import (
	"log/slog"
	"os"
)

// Init sets a JSON logger with the given level as the slog default
func Init(level slog.Level) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})
	slog.SetDefault(slog.New(handler))
}
