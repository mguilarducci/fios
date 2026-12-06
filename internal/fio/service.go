package fio

import (
	"context"
	"fmt"
	"uuid"

	"github.com/rs/zerolog"
)

type (
	// Store stores Fios.
	Store interface {
		// Create runs build with the next Number and stores the Fio it returns,
		// all in one transaction. If build fails, Create stores nothing (the
		// transaction rolls back) and returns build's error; the Store may
		// wrap it.
		Create(ctx context.Context, build func(number int) (Fio, error)) (Fio, error)
	}

	// Service creates and stores Fios.
	Service struct {
		logger zerolog.Logger
		store  Store
	}
)

// NewService returns a Service that stores Fios in store and logs through a
// child of logger with the field component "fio".
func NewService(logger *zerolog.Logger, store Store) *Service {
	return &Service{
		logger: logger.With().Str("component", "fio").Logger(),
		store:  store,
	}
}

// Create creates and stores a Fio, open in backlog, from what a person
// provides. It generates the ID as a UUID version 7 and hands the Store, with
// ctx, a build function that builds the Fio with [New] from the Number the
// Store gives it, so numbering and storing happen in one transaction.
//
// A Fio that breaks a rule is reported as [New] reports it, unwrapped, and is
// not stored. A validation error from build takes precedence over any error
// the Store returns. Any other Store error is returned wrapped. On error, Create
// returns the zero Fio and logs nothing: errors are handled once, by the
// caller. On success, it logs "fio created", with ctx, carrying the Fio's ID,
// Number and AuthorID, never its Title or Body.
func (s *Service) Create(ctx context.Context, title, body string, priority Priority, authorID uuid.UUID) (Fio, error) {
	id := ID(uuid.NewV7())

	var errBuild error

	f, err := s.store.Create(ctx, func(number int) (Fio, error) {
		built, err := New(id, number, title, body, priority, authorID)
		errBuild = err

		return built, err
	})
	if errBuild != nil {
		return Fio{}, errBuild
	}

	if err != nil {
		return Fio{}, fmt.Errorf("fio: store: %w", err)
	}

	s.logger.Info().Ctx(ctx).
		Str("fios.fio.id", f.ID.String()).
		Int("fios.fio.number", f.Number).
		Str("fios.fio.author.id", f.AuthorID.String()).
		Msg("fio created")

	return f, nil
}
