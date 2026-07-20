package pterm

import (
	"context"

	"log/slog"
)

type SlogHandler struct {
	logger *Logger
	attrs  []slog.Attr
}

func (s *SlogHandler) Enabled(_ context.Context, level slog.Level) bool {
	_ = "STUB: not implemented"
	return false
}

func (s *SlogHandler) Handle(_ context.Context, record slog.Record) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *SlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	_ = "STUB: not implemented"
	return *new(slog.Handler)
}

func (s *SlogHandler) WithGroup(_ string) slog.Handler {
	_ = "STUB: not implemented"
	return *new(slog.Handler)
}

func NewSlogHandler(logger *Logger) *SlogHandler { _ = "STUB: not implemented"; return nil }
