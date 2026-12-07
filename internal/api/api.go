// Package api serves the fios HTTP API. The OpenAPI document openapi.yaml is
// the contract; api.gen.go is generated from it (models, the Echo strict
// server and the embedded document) and is committed. The handlers translate
// between the generated types and the domain packages.
package api

import (
	"fmt"
	"log/slog"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/mguilarducci/fios/internal/fio"
	"github.com/mguilarducci/fios/internal/logging"
)

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml

// server implements [StrictServerInterface]; each domain area adds its
// operations in a file of its own.
type server struct {
	fios *fio.Service
}

// New returns an Echo that serves the API's routes, creating Fios through
// fios and logging through logger. Every request gets a request ID, taken from
// its X-Request-Id header or generated, answered in the same header and
// stored on the request's context with [logging.WithRequestID], so that every
// line the request causes can carry it. Every request is logged once, at
// error level when it ended in an error. Every routed request is validated
// against the embedded OpenAPI document before it reaches a handler, and the
// handler binds the body the validator checked. A panic is recovered, and
// every error is answered as an RFC 9457 problem that exposes no internal
// error. It fails only when the embedded document cannot be loaded.
func New(logger *slog.Logger, fios *fio.Service) (*echo.Echo, error) {
	spec, err := GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load the OpenAPI document: %w", err)
	}

	e := echo.NewWithConfig(echo.Config{
		Logger:           logger,
		HTTPErrorHandler: echo.ProblemDetailsHTTPErrorHandler(false),
	})
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, id string) {
			c.SetRequest(c.Request().WithContext(logging.WithRequestID(c.Request().Context(), id)))
		},
	}))
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		DoNotValidateServers: true,
		Skipper:              unrouted,
		Options: openapi3filter.Options{
			// kin-openapi validates no "uuid" format unless told to; without
			// this, a malformed UUID passes validation and fails binding with
			// a generic 400. Scoped to this validator, not registered globally.
			SchemaValidationOptions: []openapi3.SchemaValidationOption{
				openapi3.WithStringFormatValidator("uuid",
					openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForUUIDOfRFC9562)),
			},
		},
	}))
	RegisterHandlers(e, NewStrictHandler(server{fios: fios}, nil))

	return e, nil
}

// unrouted reports whether Echo's router found no route for the request. The
// validator skips such requests so that the router's own handlers answer them:
// 404, 405 with the Allow header RFC 9110 requires (the validator's 405 lacks
// it), or, for OPTIONS on a known path, Echo's default 204 with Allow. Both
// routers are built from the same OpenAPI document.
func unrouted(c *echo.Context) bool {
	switch c.RouteInfo().Name {
	case echo.NotFoundRouteName, echo.MethodNotAllowedRouteName:
		return true
	default:
		return false
	}
}
