// Command fios-api runs the fios API server.
package main

import (
	"context"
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
	// before Start means a signal received during start is kept and delivered
	// once start succeeds, instead of killing the process before stop hooks
	// and deferred cleanup run.
	done := app.Done()

	startCtx, cancelStart := context.WithTimeout(context.Background(), app.StartTimeout())
	defer cancelStart()

	// On a failed start fx has already stopped what had started, so there is
	// nothing left to stop.
	if err := app.Start(startCtx); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	<-done

	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancelStop()

	if err := app.Stop(stopCtx); err != nil {
		return fmt.Errorf("stop: %w", err)
	}

	return nil
}
