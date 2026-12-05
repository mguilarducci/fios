# Log with zap

The API server logs through `go.uber.org/zap`, using its typed `*zap.Logger` API, which every component receives as an explicit dependency. We chose one logging library so that every component logs the same way, to the same JSON stream. zap was not picked for raw speed: in our benchmarks (December 2026, Go 1.27.4, Apple M2, output to `io.Discard`, median of 5 runs) a message with 5 attributes costs 461 ns with native zap against 661 ns with `log/slog`'s JSON handler, only about 1.2 to 1.6 times faster, while zerolog (214 ns) and phuslu/log (125 ns) are faster still. A debug call at info level costs 54.6 ns and 1 allocation with zap against 7.7 ns and 0 allocations with slog. We chose zap for its maturity, its typed fields, its testing helpers and its fx integration: fx documents this exact setup, and mature zap servers (Caddy, etcd and Jaeger in December 2026) inject `*zap.Logger` in 51, 145 and 88 files and never call zap's global accessors.

## Conventions

- **Typed API only**: code logs with `*zap.Logger` and typed fields (`zap.String`, `zap.Error` and so on). The sugared logger is not used.
- **The logger is injected**: components declare a `*zap.Logger` dependency and fx supplies it. No global logger, and no logger in `context.Context`; request-scoped fields are decided with the HTTP server.
- **Banned calls**, enforced by forbidigo in `.golangci.yml`, with no exemption for the entrypoint: the fatal calls of the logger and the sugared logger, which exit the process; the panic and development-panic calls, matching the ban on `panic`; zap's global accessors (`zap.L`, `zap.S`), `zap.ReplaceGlobals` and the standard-log redirects (`zap.RedirectStdLog`, `zap.RedirectStdLogAt`); `zap.Must`; and `Logger.Sugar`. The entrypoint's `os.Exit` exemption matches on the lint message "only command entrypoints may exit", because type-aware findings name the variable (`l.Fatal`), not the package; zap's fatal rule has its own message so the exemption doesn't cover it. loggercheck stays off, since for zap it only checks the key-value pairs of the sugared logger.
- **Production configuration**: `run` builds the logger before the fx application, from zap's production preset (JSON lines, info level and above, caller, stack traces at error level) with two changes: ISO 8601 timestamps and no sampling, so no line is silently dropped. It writes to the writer passed to `run`, which `main` sets to standard error. The logger is assembled from a zap core over that writer, so building it cannot fail; once configuration can make it fail, `run` writes that error as plain text to the writer and returns it.
- **fx events go through the same logger** with `fxevent.ZapLogger` at debug level, set with `fx.WithLogger` on the root application so that it covers every module. At info level there is no line per constructor, invoke or hook, and fx's error events keep the error level.
- **No `Sync` while output is unbuffered**: the logger writes straight to standard error, and `Sync` on standard error fails with pipes, terminals and `/dev/null` ("bad file descriptor", "operation not supported by device", "inappropriate ioctl for device", "invalid argument"). When buffered or file output is added, `Sync` becomes a deferred call in `run`.
- **Start and stop lines**: the server logs "fios-api started" once the application has started and "fios-api stopped" once it has stopped, both at info level.
- **A single fatal report**: a start or stop error is logged once by `run`, at error level with the error as a field, apart from fx's own error event, and returned. `main` exits with status 1 without printing anything, so the output stays pure JSON.
- **Where the logger lives**: in the API's command package, next to `run`, since it is one small function. It moves into its own package under `internal/` once configuration provides its level and format, in line with [ADR 0001](0001-packages-own-their-layers.md).

## Considered Options

- **`log/slog` with its default handler**: rejected by preference, although the benchmarks show it is fast enough for this project's volume.
- **slog with a zap handler**: rejected. The handler lives in zap's experimental module (`go.uber.org/zap/exp`, v0.x), and at 752 ns it is slower than slog's own JSON handler.
- **zerolog and phuslu/log**: faster than zap, rejected in favor of zap's maturity, its testing helpers and its fx integration.
- **The sugared API**: rejected. Its loosely typed key-value pairs are checked only at run time.
- **Global loggers**: rejected. zap's own FAQ says "Avoid them where possible", and they hide a dependency that injection makes visible.
- **fx events at info level**: rejected. They log one line per constructor, invoke and hook on every start.
- **A logging package under `internal/` now**: deferred until configuration exists, since today it would hold one trivial function.
