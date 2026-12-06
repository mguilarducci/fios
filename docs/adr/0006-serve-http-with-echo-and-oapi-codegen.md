# Serve HTTP with Echo and oapi-codegen

The HTTP API is described by an OpenAPI 3.0.3 document in the repository, and the Go server code is generated from it with oapi-codegen as an Echo v5 strict server. Every request is validated against the same document before it reaches a handler, and every error is answered as an RFC 9457 problem by Echo's `ProblemDetailsHTTPErrorHandler`, with internal errors not exposed. We chose a contract-first stack so that the document, the request validation and the server code cannot disagree: the document is the single source of truth, and binding, encoding and routing are generated instead of written by hand.

## Conventions

- **One package for HTTP**: `internal/api` holds the OpenAPI document (`openapi.yaml`), the generator configuration (`oapi-codegen.yaml`), the generated code (`api.gen.go`), the handlers (one file per domain area, `fio.go` first) and the server assembly (`api.go`). It exposes one constructor that returns the configured Echo. Handlers live here, never in domain packages ([ADR 0001](0001-packages-own-their-layers.md)).
- **Generated, pinned and committed**: oapi-codegen is a `tool` directive in `go.mod`, run by a `go:generate` directive in the package (`go generate ./...`). The generated code is committed so its changes show up in review, and the `lint:generate` task (and CI) regenerates and fails when the committed code is stale. golangci-lint skips it through its standard "Code generated … DO NOT EDIT." header.
- **Generator settings**: `echo5-server`, `strict-server`, `embedded-spec` and `models`; Go names use initialisms (`name-normalizer: ToCamelCaseWithInitialisms`, so `AuthorID`); `format: uuid` maps to the standard library's `uuid.UUID`, the type the domain uses. No template overrides.
- **The strict server interface**: each documented status code has a generated response type, so a handler cannot return an undocumented success shape. Per-request data reaches handlers through `context.Context`.
- **Handlers only translate**: generated request → domain service → generated response. The conversion between domain and generated types lives in the handler file, so domain types carry no serialization.
- **Errors are returned, not written**: a handler returns an error and Echo's error handler writes the problem. A domain validation failure (`errors.Is(err, fio.ErrValidation)`) becomes a generic `400` that wraps the domain error for the request log; any other error becomes an opaque `500`. Handlers never return the generated error response types.
- **Contract shape**: paths carry the `/api/v1` prefix literally, with no `servers` base URL; JSON names are snake_case; request bodies set `additionalProperties: false`, so a field the server decides or an unknown field is rejected; a `201` sets `Location` to the created resource; every operation documents its `400` and `500` responses as `application/problem+json` with a shared `Problem` schema (`type`, `title`, `status`, `detail`, `instance`), so clients know the error format before they meet it.
- **Request validation** uses `oapi-codegen/echo-v5-middleware` with the embedded document and `DoNotValidateServers: true`. It keeps the value it validated, which the strict server binds, so a handler receives exactly the body that was checked.

## Considered Options

- **OpenAPI 3.1**: rejected for now. kin-openapi validates 3.1 documents with its JSON Schema 2020-12 validator, whose error messages include the request's values, and its option to leave schema error details out cannot be combined with that validator. 3.0.3 expresses everything the contract needs.
- **Hand-written handlers with Echo's binder**: rejected. Binding, encoding and routing would duplicate the document by hand, and nothing would keep the two in step.
- **oapi-codegen's non-strict Echo server**: rejected. Its handlers receive `*echo.Context` and write responses themselves, so the response shape is not tied to the documented status codes.
