package fio

import (
	"context"
	"fmt"
	"uuid"

	"go.uber.org/zap"
)

type (
	// Numberer hands out the next Number for a new Fio.
	Numberer interface {
		NextNumber(ctx context.Context) (int, error)
	}

	// Service creates Fios.
	Service struct {
		logger   *zap.Logger
		numberer Numberer
	}
)

// NewService returns a Service that takes Numbers from numberer and logs
// through logger, named "fio".
func NewService(logger *zap.Logger, numberer Numberer) *Service {
	return &Service{logger: logger.Named("fio"), numberer: numberer}
}

// Create creates a Fio, open in backlog, from what a person provides. It
// generates the ID as a UUID version 7 and takes the next Number from the
// Numberer, passing ctx through, before building the Fio with [New].
//
// A Numberer error is returned wrapped. A Fio that breaks a rule is reported
// as [New] reports it, after its Number has already been taken. On error,
// Create returns the zero Fio and logs nothing: errors are handled once, by
// the caller. On success, it logs "fio created" with the Fio's ID, Number and
// AuthorID, never its Title or Body.
func (s *Service) Create(ctx context.Context, title, body string, priority Priority, authorID uuid.UUID) (Fio, error) {
	id := ID(uuid.NewV7())

	number, err := s.numberer.NextNumber(ctx)
	if err != nil {
		return Fio{}, fmt.Errorf("fio: next number: %w", err)
	}

	f, err := New(id, number, title, body, priority, authorID)
	if err != nil {
		return Fio{}, err
	}

	s.logger.Info("fio created",
		zap.String("fios.fio.id", f.ID.String()),
		zap.Int("fios.fio.number", f.Number),
		zap.String("fios.fio.author.id", f.AuthorID.String()),
	)

	return f, nil
}
