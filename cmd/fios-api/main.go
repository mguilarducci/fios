// Command fios-api runs the fios API server.
package main

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/fx"
)

// main is the single exit point of the process. Everything else, every
// deferred call included, lives in run, so deferred work always runs.
func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

// options returns the fx options of the production application. It is the
// single place where providers are added.
func options() fx.Option {
	return fx.Options()
}

// run builds the application from the production options plus extra, which
// only tests pass. It starts the application, waits until it is asked to stop
// (SIGINT, SIGTERM or fx's Shutdowner) and stops it, with fx's start and stop
// timeouts bounding each step.
func run(extra ...fx.Option) error {
	app := fx.New(options(), fx.Options(extra...))

	startCtx, cancelStart := context.WithTimeout(context.Background(), app.StartTimeout())
	defer cancelStart()

	// On a failed start fx has already stopped what had started, so there is
	// nothing left to stop.
	if err := app.Start(startCtx); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	<-app.Done()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancelStop()

	if err := app.Stop(stopCtx); err != nil {
		return fmt.Errorf("stop: %w", err)
	}

	return nil
}
