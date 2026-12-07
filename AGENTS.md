# AGENTS.md

## Agent skills

### Issue tracker

Issues and specs are tracked in GitHub Issues (`mguilarducci/fios`) via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root, created lazily. See `docs/agents/domain.md`.

## Commands

All tooling is pinned in `mise.toml` and run through mise tasks (`mise-tasks/` holds the scripted ones). `mise install` installs the tools and the lefthook git hooks.

- `mise run test`: tests with `-race -shuffle=on` via gotestsum (same flags as CI)
- Single test: `go test -race -run 'TestName' ./internal/fio`
- `mise run fmt [files]`: format with `golangci-lint fmt`
- `mise run lint`: every read-only lint (fmt, golangci-lint, `go fix -diff`, `go mod tidy -diff`, licenses, actionlint/zizmor, gitleaks)
- `mise run lint:<name>`: one lint, e.g. `lint:go`, `lint:gomod`
- `mise run check`: `lint` + `lint:vuln` (govulncheck, needs network) + `test`; run before pushing

Hooks: pre-commit formats staged Go files and scans for secrets; pre-push runs `check` on each pushed tip in a temporary worktree. Skip individual hook commands with `LEFTHOOK_EXCLUDE=<names>` (see README).

Tool versions are duplicated between `mise.toml`, the `tool` directives in `go.mod`, and `.github/workflows/ci.yml`; CI is the source of truth, so keep them aligned when bumping.

## Code layout

Before adding, moving or splitting Go code under `internal/`, read `docs/adr/0001-packages-own-their-layers.md`: it defines what a package is, which files it grows, how a big file splits, and why domain types carry no serialization.

- `cmd/fios-server`: the API server entrypoint, wired by hand with no dependency injection framework (ADR 0003). `main` only calls `run`; `run` builds the zap logger, derives a context from `signal.NotifyContext` (SIGINT, SIGTERM) and, until the HTTP server lands, logs a start line, waits for that context and logs a stop line. Once `run` can fail, it logs the error once and `main` exits 1. Constructors are called and dependencies passed here. The command has no tests. See ADR 0003 and 0004.
- `internal/<package>`: one directory per domain area, holding all its layers (ADR 0001). Currently only `internal/fio`, the Fio domain type. Packages under `internal/` carry no serialization tags or JSON code.
- Domain operations (ADR 0005): methods with value receivers that return a new value (or the zero value and an error) and never mutate the receiver, such as `Fio.MoveTo`. Fields stay exported.
- Validation (ADR 0002): `validate` struct tags backed by a package-private go-playground/validator instance in `validation.go`; domain tags delegate to methods on the type (no `oneof`). `Validate()` returns every broken rule joined with `errors.Join`, each mapped to an exported sentinel in `errors.go`, or `ErrInvalid` wrapping the original. Every sentinel is an `ErrValidation`, so `errors.Is(err, ErrValidation)` recognizes any validation failure.

## Lint-enforced rules

`.golangci.yml` (forbidigo) bans: `panic`, `os.Exit` outside `main`, `fmt.Print*`/`print`, `os.Getenv`/`LookupEnv`, `http.Get`/`DefaultClient`, `log.Fatal*`, zap's Fatal/Panic/DPanic, zap globals (`zap.L`, `zap.S`, `ReplaceGlobals`), `zap.Must` and `Logger.Sugar`. Inject `*zap.Logger` and use typed fields; return errors instead of exiting.
