// Command fios-api runs the fios API server.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"go.uber.org/fx"
)

// main is the single exit point of the process: it reports run's error and
// exits with status 1. Everything else, every deferred call included, lives
// in run, so deferred work always runs.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// options returns the fx options of the production application. It is the
// single place where providers are added.
func options() fx.Option {
	return fx.Options()
}

// run builds the application from the production options plus extra, then
// starts it, waits until it is asked to stop (SIGINT, SIGTERM or fx's
// Shutdowner) and stops it, with fx's start and stop timeouts bounding each
// step. extra is for tests only; production providers go in options.
func run(extra ...fx.Option) error {
	app := fx.New(options(), fx.Options(extra...))

	// fx listens for SIGINT and SIGTERM only once Done is called. Calling it
	// before Start means a signal received during start is delivered once
	// start succeeds, instead of killing the process before stop hooks and
	// deferred cleanup run.
	done := app.Done()

	startCtx, cancelStart := context.WithTimeout(context.Background(), app.StartTimeout())
	defer cancelStart()

	if err := app.Start(startCtx); err != nil {
		startErr := fmt.Errorf("start: %w", err)

		// After a start timeout the start keeps running in fx, so nothing is
		// stopped: stopping would tear down hooks under the one still
		// starting. The hooks that started are left running and the process
		// exits, which also ends signal handling.
		if startCtx.Err() != nil {
			return startErr
		}

		// When a start hook returns an error, fx has already stopped the hooks
		// that had started, so stop only releases the signal handling that
		// Done registered. A signal received during start is dropped.
		return errors.Join(startErr, stop(app))
	}

	<-done

	return stop(app)
}

// stop stops app with a context bounded by fx's stop timeout.
func stop(app *fx.App) error {
	ctx, cancel := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancel()

	if err := app.Stop(ctx); err != nil {
		return fmt.Errorf("stop: %w", err)
	}

	return nil
}
