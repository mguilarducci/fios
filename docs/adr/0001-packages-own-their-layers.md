# Packages own their layers

Code is organized by domain, not by layer. A **package** is a directory directly under `internal/` (for example `internal/fio`), and it holds every layer of its area: there are no layer-first directories such as `internal/domain/` or `internal/application/` above it. We chose this so that understanding one area means reading one directory, and so the layout grows by a single rule instead of a new arrangement each time.

## Growth convention

This is a convention, not an invariant:

- A package starts with `<package>.go`.
- `service.go` and `errors.go` are expected eventually, and each is created only once it has content. No empty placeholder files.
- `validation.go` is created once a package has validation (see [ADR 0002](0002-validate-with-go-playground-validator.md)).
- A test file mirrors its source file's name (`fio.go` and `fio_test.go`).

## Splitting a file

Any file that grows too big, `<package>.go` included, becomes a directory of the same name, and the file stops existing: `x.go` and `x/` never sit side by side. That directory is a real Go subpackage with its own boundary, so unexported identifiers are no longer shared with the parent. When the subpackage shares its parent's name (a `fio` subpackage inside `internal/fio`), the collision is accepted and resolved with import aliases.

## Pure domain

Domain types carry no serialization: no serialization struct tags (`json`, `yaml`, `db` and similar), no `MarshalJSON`/`UnmarshalJSON`, no `encoding/json` import. `validate` tags are allowed, as described in [ADR 0002](0002-validate-with-go-playground-validator.md). Transport formats stay out of the domain. Where serialization lives is not decided here.

## Considered Options

- **Layer-first organization** (`domain/`, `application/`, `infrastructure/` at the top, each split by area below): rejected. One area's code ends up spread across several top-level directories, so every change jumps between them, and the layers become the first thing a reader sees instead of the domain.

## Open questions

- Access from outside a parent package is deferred, with no rule decided: which attributes, types and constructors are exported, and whether outside code reads fields directly (for example `Fio` fields) or goes through methods.
