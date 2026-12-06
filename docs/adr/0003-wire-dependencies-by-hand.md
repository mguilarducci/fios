# Wire dependencies by hand

The API server, `fios-server`, is assembled by hand in its command package, without a dependency injection framework. An earlier version of this decision used `go.uber.org/fx`, but fx never managed a component: the application it started was empty, and its event logger, lifecycle hooks and graph validation were code kept for a framework with no job. The server's dependencies form a short, fixed chain (logger, database pool, migrations, the Fio store and service, the HTTP server), which plain constructor calls express directly, and the one lifecycle that needs managing, serving HTTP until a signal arrives and then draining in-flight requests, is what the HTTP framework's own start configuration already does.

## Conventions

- **Wiring lives in the command**: `cmd/fios-server` builds every component by calling its constructor and passes each dependency explicitly. No package under `internal/` builds its own dependencies, in line with [ADR 0001](0001-packages-own-their-layers.md).
- **Constructors stay plain Go**: they take their dependencies as arguments and return plain values, so a component can be built and tested without the command.
- **A single exit point**: `main` only calls `run`, and when it returns an error, exits with status 1. `run` has already logged the error once ([ADR 0004](0004-log-with-zap.md)), so `main` prints nothing. Every deferred call lives inside `run` or the functions it calls, so deferred cleanup runs on every exit path.
- **Signals end the process through a context**: `run` derives its context with `signal.NotifyContext` on SIGINT and SIGTERM and stops listening for signals when it returns. A signal cancels the context; it never exits the process directly.
- **Echo's start configuration owns the lifecycle** once the HTTP server lands: `run` starts Echo with `echo.StartConfig.Start`, passing that signal context. `Start` listens, serves, and when the context is canceled shuts the server down gracefully (10 seconds by default), returning `nil` after a clean stop and the error when listening or serving fails. Cleanup that must follow the drain, such as closing the database pool, is a `defer` written before the server starts. A shutdown that exceeds the grace period is only logged by Echo and does not change the exit status.
- **Until then**, `run` logs that the server started, blocks until the signal context is canceled, and logs that it stopped.
- **The command is not unit tested**: its assembly is covered by the tests of the packages it wires, and the HTTP server's tests build the configured Echo through its package's constructor.

## Considered Options

- **go.uber.org/fx**: replaced. It added a dependency graph, lifecycle hooks with their own timeouts, an event logger and a graph validation test for an application that served nothing, and its signal handling and start/stop timeouts duplicated what Echo's start configuration provides.
- **google/wire**: rejected. It was archived in August 2025 and is no longer maintained, and it generates code without managing a lifecycle.
- **samber/do v2**: rejected. Its adoption is small (188 importing modules on pkg.go.dev in December 2026), which makes it a riskier long-term dependency for a chain this short.
- **A hand-written lifecycle** (start and stop functions per component, run in order): rejected. Only the HTTP server has a lifecycle; the database pool closes with a `defer`, and migrations run once before serving.
