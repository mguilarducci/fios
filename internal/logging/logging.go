// Package logging builds the logger the server writes through. Components
// receive it as a *zerolog.Logger through their constructor; it is never
// global and never stored in a context.Context (ADR 0004).
package logging

import (
	"context"
	"io"

	"github.com/rs/zerolog"
)

type (
	// requestIDKey is the context key of the request ID. Its type is
	// unexported so that only this package reads or writes the value.
	requestIDKey struct{}

	// requestIDHook writes the request ID carried by an event's context.
	requestIDHook struct{}
)

// New returns a logger that writes one JSON object per line to w, at info
// level and above, each with a timestamp, under zerolog's default field names
// (level, time, message, error). It adds no caller and no service field.
// Timestamps follow zerolog.TimeFieldFormat, which the command sets once at
// startup. An event given, through Event.Ctx, a context that carries a request
// ID (see [WithRequestID]) writes it as request_id.
func New(w io.Writer) *zerolog.Logger {
	logger := zerolog.New(w).Level(zerolog.InfoLevel).With().Timestamp().Logger().Hook(requestIDHook{})

	return &logger
}

// WithRequestID returns a copy of ctx that carries the request ID id, which
// every event logged with that context writes as request_id.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// Run writes the request ID from the event's context, if it carries one, as
// request_id, the key Echo's request logger uses.
func (requestIDHook) Run(e *zerolog.Event, _ zerolog.Level, _ string) {
	if id, ok := e.GetCtx().Value(requestIDKey{}).(string); ok {
		e.Str("request_id", id)
	}
}
