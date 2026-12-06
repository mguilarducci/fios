# AGENTS.md

## Agent skills

### Issue tracker

Issues and specs are tracked in GitHub Issues (`mguilarducci/fios`) via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root, created lazily. See `docs/agents/domain.md`.

## Commands

All tooling is pinned in `mise.toml` and run through mise tasks (`mise-tasks/` holds the scripted ones), except the code generators (oapi-codegen, sqlc): they are pinned only as `go tool` directives in go.mod and run by `go generate`. `mise install` installs the tools and the lefthook git hooks.

- `mise run db`: start the local Postgres 19 (ADR 0007) from `compose.yaml` with `docker compose up --wait` (retried once, for two worktrees starting it at the same moment), or reuse it when it is already running. The compose project name is fixed to `fios`, so every worktree (and the pre-push hook's temporary worktree) shares one container on `127.0.0.1:5432`. Needs Docker.
- `mise run test`: tests with `-race -shuffle=on` via gotestsum (same flags as CI); depends on `db` and sets the libpq `PG*` variables (`PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`), as the CI test job does for its `postgres:19` service container
- Single test: `go test -race -run 'TestName' ./internal/fio` (a test that needs Postgres also needs `mise run db` and the `PG*` variables from the `test` task)
- `mise run fmt [files]`: format with `golangci-lint fmt`
- `mise run lint`: every read-only lint (fmt, `go generate` staleness on a temp copy, golangci-lint, `go fix -diff`, `go mod tidy -diff`, licenses, actionlint/zizmor, gitleaks)
- `go generate ./...`: regenerate the committed generated code: `internal/api/api.gen.go` from `internal/api/openapi.yaml` (oapi-codegen) and `internal/fio/postgres/internal/sqlc` from `sqlc.yaml` (sqlc; the schema is `internal/migrations`, the queries `internal/fio/postgres/queries`), both pinned only as `go tool` directives in go.mod; commit the result, `lint:generate` fails when it is stale or edited by hand
- `mise run lint:<name>`: one lint, e.g. `lint:go`, `lint:gomod`
- `mise run check`: `lint` + `lint:vuln` (govulncheck, needs network) + `test`; run before pushing

Hooks: pre-commit formats staged Go files and scans for secrets; pre-push runs `check` on each pushed tip in a temporary worktree. Skip individual hook commands with `LEFTHOOK_EXCLUDE=<names>` (see README).

Tool versions are duplicated between `mise.toml`, the `tool` directives in `go.mod`, and `.github/workflows/ci.yml`, and the Postgres image (pinned by digest) between `compose.yaml` and the CI test job's service container; CI is the source of truth, so keep them aligned when bumping. Dependabot bumps the image in `compose.yaml` only; copy the digest to `ci.yml` by hand.

## Code layout

Before adding, moving or splitting Go code under `internal/`, read `docs/adr/0001-packages-own-their-layers.md`: it defines what a package is, which files it grows, how a big file splits, and why domain types carry no serialization.

- `cmd/fios-server`: the API server entrypoint, wired by hand with no dependency injection framework (ADR 0003). `main` only calls `run`, passing `os.Stdout`, and exits 1 when `run` returns an error, which `run` has logged once. `run` sets `zerolog.TimeFieldFormat` to RFC 3339 with nanoseconds (the only zerolog global) and builds the logger with `logging.New(out)`; `serve` derives a context from `signal.NotifyContext` (SIGINT, SIGTERM), creates the pgx pool with `pgxpool.New(ctx, "")` (pgx reads the `PG*` variables), defers closing it, pings it with a 5-second deadline, runs `migrations.Migrate`, builds `postgres.NewStore`, `fio.NewService` and `api.New`, and serves with `echo.StartConfig{Address: ":8080", HideBanner: true}.Start`, which drains in-flight requests on the signal before the pool closes. Libraries needing a `*slog.Logger` get `slog.New(zerolog.NewSlogHandler(*logger))`. A failed ping, migration or listen fails startup. Constructors are called and dependencies passed here. The command has no tests. See ADR 0003 and 0004.
- `internal/<package>`: one directory per domain area, holding all its layers (ADR 0001). Currently `internal/fio`, the Fio domain type and service, with its Postgres adapter in `internal/fio/postgres`. Domain packages carry no serialization tags or JSON code.
- `internal/logging`: builds the zerolog logger (ADR 0004): JSON lines, info level, timestamp, zerolog's default field names, no caller or service field. Components take `*zerolog.Logger` in their constructor and keep a child with a `component` field (`fio` for the service); log calls on a request path pass `.Ctx(ctx)`, and a hook installed by `New` writes the request ID that `WithRequestID` stored on that context as `request_id`. Libraries that need a `*slog.Logger` (Echo) get `slog.New(zerolog.NewSlogHandler(*logger))` over the same logger. The logger is never global and never stored in a `context.Context`. Not tested: its only behavior is log output, and no test asserts logs (tests pass `zerolog.Nop()`).
- `internal/api`: the HTTP transport (ADR 0006). `openapi.yaml` (OpenAPI 3.0.3) is the contract; `api.gen.go` is generated from it (Echo v5 strict server, models, embedded spec) and committed, never edited. `api.go` holds `New(logger *slog.Logger, fios *fio.Service)`, which returns the configured Echo (middleware outermost first: `RequestID` storing the ID with `logging.WithRequestID`, the default `RequestLogger()`, `Recover`, the validator; answering every error as an RFC 9457 problem) or an error when that document cannot be loaded; handlers live in one file per domain area (`fio.go`), only translate between generated types and the domain service, and return errors instead of writing them (`fio.ErrValidation` as `echo.ErrBadRequest.Wrap(err)`, anything else as is, an opaque 500). Tests are black-box through `New`, `httptest` and `ServeHTTP`, with the real service over a fake store.
- `internal/fio/postgres`: the Postgres adapter of `fio.Store` (ADR 0007). `NewStore(pool)` returns a `*Store` whose `Create` begins a transaction on the pool, takes the next Number from the single-row `fio_number` counter (`INSERT ... ON CONFLICT DO UPDATE ... RETURNING`, so a rollback returns it), calls build, inserts the Fio (never writing Status, which the database derives from Phase) and commits; any error, build's included, rolls back and comes back wrapped (`fio.Service.Create` still returns build's error as is). The query SQL lives in `queries/`; sqlc, run by the `go:generate` line in `doc.go`, generates the data access code into `internal/sqlc`, which only the adapter can import and which uses the domain types through the overrides in `sqlc.yaml`. The generated code is committed, never edited and not tested directly: tests go through `fio.Service.Create` over a real store on `migrationstest.NewPool(t)`.
- `internal/migrations`: every database migration (ADR 0007), one ordered sequence for all domains: goose SQL files numbered `00001_...`, each with a working Up and Down section, embedded with `embed.FS` and exposed by `Files()`. `Migrate(ctx, pool, logger)` applies the pending ones through goose's Provider API, each in its own transaction, under a Postgres session advisory lock, on a `*sql.DB` taken from the `pgxpool.Pool` with `stdlib.OpenDBFromPool`, logging through a `*slog.Logger` (the slog adapter over the zerolog logger). Tests run on real databases from `migrationstest`.
- `internal/migrations/migrationstest`: `NewPool(t)` gives a test its own fully migrated database (ADR 0007). The first call in a process builds the template database `tpl_<hash of the migration files>`, unless it exists, under an advisory lock and into `tmp_<hash>` renamed when done, so parallel test processes never race or clone a half-built template. Every call clones it with `CREATE DATABASE ... TEMPLATE`, connects with the `PG*` variables, and on cleanup closes the pool and drops the database. Without Postgres the test fails, never skips. Templates of older migrations stay in the local volume; drop them by hand if they pile up.
- Domain operations (ADR 0005): methods with value receivers that return a new value (or the zero value and an error) and never mutate the receiver, such as `Fio.MoveTo`. Fields stay exported.
- Validation (ADR 0002): `validate` struct tags backed by a package-private go-playground/validator instance in `validation.go`; domain tags delegate to methods on the type (no `oneof`). `Validate()` returns every broken rule joined with `errors.Join`, each mapped to an exported sentinel in `errors.go`, or `ErrInvalid` wrapping the original. Every sentinel is an `ErrValidation`, so `errors.Is(err, ErrValidation)` recognizes any validation failure.

## Lint-enforced rules

`.golangci.yml` (forbidigo) bans: `panic`, `os.Exit` outside `main`, `fmt.Print*`/`print`, `os.Getenv`/`LookupEnv`, `http.Get`/`DefaultClient`, `log.Fatal*`, zerolog's global logger package (`github.com/rs/zerolog/log`), `zerolog.SetGlobalLevel` and zerolog's global settings (only `run` sets `TimeFieldFormat`, under a `nolint` directive), zerolog's `Fatal`/`Panic` events, `Logger.UpdateContext`, `zerolog.Ctx` and `Logger.WithContext`. Inject `*zerolog.Logger`; return errors instead of exiting. `zerologlint` catches an event never dispatched with `Msg`/`Send`, and `sloglint` checks `log/slog` calls.
