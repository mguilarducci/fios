// Package api serves the fios HTTP API. The OpenAPI document openapi.yaml is
// the contract; api.gen.go is generated from it (models, the Echo strict
// server and the embedded document) and is committed. The handlers translate
// between the generated types and the domain packages.
package api

import (
	"github.com/labstack/echo/v5"

	"github.com/mguilarducci/fios/internal/fio"
)

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml

// server implements [StrictServerInterface]; each domain area adds its
// operations in a file of its own.
type server struct {
	fios *fio.Service
}

// New returns an Echo that serves the API's routes, creating Fios through
// fios.
func New(fios *fio.Service) *echo.Echo {
	e := echo.New()
	RegisterHandlers(e, NewStrictHandler(server{fios: fios}, nil))

	return e
}
