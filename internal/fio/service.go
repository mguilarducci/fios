package fio

import (
	"context"
	"fmt"
	"uuid"
)

type (
	// Numberer hands out the next Number for a new Fio.
	Numberer interface {
		NextNumber(ctx context.Context) (int, error)
	}

	// Service creates Fios.
	Service struct {
		numberer Numberer
	}
)

// NewService returns a Service that takes Numbers from numberer.
func NewService(numberer Numberer) *Service {
	return &Service{numberer: numberer}
}

// Create creates a Fio, open in backlog, from what a person provides. It
// generates the ID as a UUID version 7 and takes the next Number from the
// Numberer, passing ctx through, before building the Fio with [New].
//
// A Numberer error is returned wrapped. A Fio that breaks a rule is reported
// as [New] reports it, after its Number has already been taken. On error,
// Create returns the zero Fio.
func (s *Service) Create(ctx context.Context, title, body string, priority Priority, authorID string) (Fio, error) {
	id := ID(uuid.NewV7().String())

	number, err := s.numberer.NextNumber(ctx)
	if err != nil {
		return Fio{}, fmt.Errorf("fio: next number: %w", err)
	}

	return New(id, number, title, body, priority, authorID)
}
