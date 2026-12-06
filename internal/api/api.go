// Package api serves the fios HTTP API. The OpenAPI document openapi.yaml is
// the contract; api.gen.go is generated from it (models, the Echo strict
// server and the embedded document) and is committed. The handlers translate
// between the generated types and the domain packages.
package api

import (
	"fmt"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/mguilarducci/fios/internal/fio"
)

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml

// server implements [StrictServerInterface]; each domain area adds its
// operations in a file of its own.
type server struct {
	fios *fio.Service
}

// New returns an Echo that serves the API's routes, creating Fios through
// fios. Every request is validated against the embedded OpenAPI document
// before it reaches a handler, and the handler binds the body the validator
// checked. It fails only when the embedded document cannot be loaded.
func New(fios *fio.Service) (*echo.Echo, error) {
	spec, err := GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load the OpenAPI document: %w", err)
	}

	e := echo.New()
	e.Use(echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		DoNotValidateServers: true,
	}))
	RegisterHandlers(e, NewStrictHandler(server{fios: fios}, nil))

	return e, nil
}
