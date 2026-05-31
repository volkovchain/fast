// Package logger configures a zero-allocation structured logger (zerolog).
//
// Performance note: zerolog writes structured JSON directly to the output with
// zero allocations on the hot path. We deliberately do NOT use the pretty
// ConsoleWriter (which reflects and allocates per line) — emitting JSON to
// stdout is the fast path and is exactly what log collectors expect in
// production. Trading developer-friendly console output for throughput is an
// intentional choice for this service.
package logger

import (
	"os"

	"github.com/rs/zerolog"
)

// New builds a zerolog.Logger that writes JSON to stdout at the given level.
// An unrecognized level falls back to info.
func New(level string) zerolog.Logger {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	// Unix-millisecond timestamps are cheaper to format than RFC3339.
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs

	return zerolog.New(os.Stdout).
		Level(lvl).
		With().
		Timestamp().
		Str("service", "fast").
		Logger()
}
