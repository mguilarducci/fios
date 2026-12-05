# Wire dependencies with fx

The API server is assembled with `go.uber.org/fx`. We chose one dependency injection library so that every component is wired, started and stopped the same way, instead of each one reinventing its shutdown order, timeouts and error handling. fx gives us a dependency graph that is checked before anything runs, and a lifecycle that starts components in dependency order, stops them in reverse, and bounds both with a timeout. It is also the most adopted maintained option: in December 2026 it had 3,083 importing modules on pkg.go.dev, and server projects such as Temporal, Cadence, Lotus, Celestia node and Kubo depend on it.

## Conventions

- **fx lives only in the API's command package** (`cmd/fios-api`). No package under `internal/` imports fx, so domain code stays free of framework concerns, in line with [ADR 0001](0001-packages-own-their-layers.md).
- **Constructors stay plain Go**: they take and return plain values and can be called without fx, so a component can be used and tested without building an application.
- **The graph is declared in one place**: a single function in the command package returns the production fx options, and it is where providers are added.
- **The lifecycle is driven by hand**: `run` delegates the lifecycle to `serve`, which creates the application, takes its `app.Done()` channel (SIGINT, SIGTERM or a shutdown requested through `fx.Shutdowner`), starts the application with a context bounded by `app.StartTimeout()`, waits on that channel, stops it with a context bounded by `app.StopTimeout()`, and returns the error, wrapped with the step that failed. When a start hook returns an error, fx rolls back the hooks that had started, and `serve` calls stop only to release fx's signal handling. On a start timeout the start keeps running inside fx, so `serve` stops nothing: the hooks that already started are not stopped, and the process exits. `Done` is taken before start so that a signal received during start does not kill the process: it is delivered once start succeeds, and after a failed start it is dropped and `serve` returns the start error. Start is bounded only by its timeout, so Ctrl-C does not abort a hung start at once. Timeouts change only through `fx.StartTimeout` and `fx.StopTimeout`, when there is a concrete reason. An exit code passed to the shutdowner with `fx.ExitCode` is not propagated yet, tracked in [#58](https://github.com/mguilarducci/fios/issues/58).
- **Start hooks only schedule work**: long-running work runs in a goroutine started by the start hook, which then returns. The stop hook stops that work.
- **A single exit point**: `main` only calls `run`, and when it returns an error, exits with status 1. `run` has already logged the error ([ADR 0004](0004-log-with-zap.md)). Every deferred call lives inside `run` or the functions it calls, so deferred cleanup runs on every exit path.
- **The graph is validated in a test**: a test passes the production options to `fx.ValidateApp`, which checks the graph without running constructors or hooks, so a missing dependency fails CI instead of a deploy.
- **Unit tests never use fx**: tests of `internal/` packages call constructors directly. The lifecycle is tested through `run`, with extra options, and without operating system signals.
- **Not used**: `app.Run()`, `app.Wait()`, `signal.NotifyContext`, `fx.Module`, `fxtest` and a custom fx event logger wrapper.

## Considered Options

- **google/wire**: rejected. It was archived in August 2025 and is no longer maintained, and it generates code without managing a lifecycle.
- **samber/do v2**: rejected. Its adoption is small (188 importing modules on pkg.go.dev in December 2026), which makes it a riskier long-term dependency.
- **Manual wiring**: rejected. It has no lifecycle management, so start order, stop order, timeouts and error handling would be written by hand for every component.
- **`app.Run()`**: rejected. None of the six fx users surveyed (Temporal, Cadence, Celestia node, Lotus, Kubo and go-libp2p) relies on it, and it exits the process on a failed start or stop, which skips deferred cleanup.
- **Per-package fx modules** (an fx file inside each package under `internal/`): deferred. It is expected once a package has services with dependencies, and adopting it requires a new ADR.
- **Capturing the real error of a hook that hangs past its deadline**: left out for now. When a hook outlives its timeout, `run` returns fx's deadline error rather than the hook's own error.
