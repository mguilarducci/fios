package api

import (
	"context"
	"errors"
	"uuid"

	"github.com/labstack/echo/v5"

	"github.com/mguilarducci/fios/internal/fio"
)

// CreateFio creates a Fio from the request body through the fio service and
// answers 201 with the created Fio and its Location. An absent body creates a
// Fio with an empty Body. A Fio that breaks a domain rule is a generic 400
// Bad Request: the domain error is wrapped for the server's eyes only, never
// shown to the client. Any other error is returned as is, an opaque 500.
func (s server) CreateFio(ctx context.Context, request CreateFioRequestObject) (CreateFioResponseObject, error) {
	req := request.Body

	var body string
	if req.Body != nil {
		body = *req.Body
	}

	f, err := s.fios.Create(ctx, req.Title, body, fio.Priority(req.Priority), req.AuthorID)
	if errors.Is(err, fio.ErrValidation) {
		return nil, echo.ErrBadRequest.Wrap(err)
	}

	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler answers any other error as an opaque 500; wrapping adds nothing.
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
