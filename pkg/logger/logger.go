package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

// traefikLogWriter implements io.Writer and writes directly to stdout
type traefikLogWriter struct{}

func (w *traefikLogWriter) Write(p []byte) (n int, err error) {
	// Write directly to stdout - let the consumer decide routing
	return os.Stdout.Write(p)
}

// CreateLogger creates a configured logger based on the provided settings.
// Logs are written to stdout (Traefik will handle routing).
func CreateLogger(ctx context.Context, name, level, format string) *slog.Logger {
	var logLevel slog.Level
	level = strings.ToLower(level)
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
		if level != "" {
			slog.Warn("Unknown log level", "level", level)
		}
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	// Create a writer that writes directly to stdout
	writer := &traefikLogWriter{}

	var handler slog.Handler
	format = strings.ToLower(format)
	if format == "json" {
		handler = slog.NewJSONHandler(writer, opts)
	} else {
		handler = slog.NewTextHandler(writer, opts)
		format = "text" // normalize format name
	}

	return slog.New(handler).With("plugin", name)
}
