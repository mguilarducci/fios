// Package logging builds the logger the server writes through. Components
// receive it as a *zerolog.Logger through their constructor; it is never
// global and never stored in a context.Context (ADR 0004).
package logging

import (
	"io"

	"github.com/rs/zerolog"
)

// New returns a logger that writes one JSON object per line to w, at info
// level and above, each with a timestamp, under zerolog's default field names
// (level, time, message, error). It adds no caller and no service field.
// Timestamps follow zerolog.TimeFieldFormat, which the command sets once at
// startup.
func New(w io.Writer) *zerolog.Logger {
	logger := zerolog.New(w).Level(zerolog.InfoLevel).With().Timestamp().Logger()

	return &logger
}
