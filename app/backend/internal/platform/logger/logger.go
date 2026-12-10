package logger

import (
	"io"
	"log/slog"
)

// New returns JSON logs in production and readable text logs otherwise.
func New(w io.Writer, production bool) *slog.Logger {
	if production {
		return slog.New(slog.NewJSONHandler(w, nil))
	}
	return slog.New(slog.NewTextHandler(w, nil))
}
