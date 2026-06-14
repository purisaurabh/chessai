// Package logger provides a thin wrapper around the standard library's
// structured logger (log/slog) configured for the application.
package logger

import (
	"context"
	"log/slog"
	"os"
)

// ctxKey is an unexported type to avoid context key collisions.
type ctxKey struct{}

// New builds a structured logger. In production it emits JSON; in development it
// emits human-readable text. The level is DEBUG outside production.
func New(env string) *slog.Logger {
	level := slog.LevelDebug
	if env == "production" {
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

// WithContext stores a logger in the context so handlers can enrich it with
// request-scoped attributes (e.g. request_id).
func WithContext(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext retrieves the request-scoped logger, falling back to the default.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
