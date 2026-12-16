package logger

import (
	"io"
	"log/slog"
)

func New(w io.Writer, verbosity int) *slog.Logger {
	lvl := slog.LevelWarn
	switch {
	case verbosity >= 2:
		lvl = slog.LevelDebug
	case verbosity == 1:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: lvl}))
}
