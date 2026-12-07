package api

import (
	"context"
	"uuid"

	"github.com/mguilarducci/fios/internal/fio"
)

// CreateFio creates a Fio from the request body through the fio service and
// answers 201 with the created Fio and its Location. An absent body creates a
// Fio with an empty Body. Errors are returned as the service reports them.
func (s server) CreateFio(ctx context.Context, request CreateFioRequestObject) (CreateFioResponseObject, error) {
	req := request.Body

	var body string
	if req.Body != nil {
		body = *req.Body
	}

	f, err := s.fios.Create(ctx, req.Title, body, fio.Priority(req.Priority), req.AuthorID)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps the service's errors to HTTP; wrapping adds nothing.
	}

	return CreateFio201JSONResponse{
		Body:    fioFromDomain(f),
		Headers: CreateFio201ResponseHeaders{Location: "/api/v1/fios/" + f.ID.String()},
	}, nil
}

// fioFromDomain converts a domain Fio to its API representation.
//
//nolint:gocritic // hugeParam: fio.Fio is passed by value everywhere (ADR 0005).
func fioFromDomain(f fio.Fio) Fio {
	return Fio{
		ID:       uuid.UUID(f.ID),
		Number:   f.Number,
		Title:    f.Title,
		Body:     f.Body,
		Priority: Priority(f.Priority),
		Status:   Status(f.Status),
		Phase:    Phase(f.Phase),
		AuthorID: f.AuthorID,
	}
}
