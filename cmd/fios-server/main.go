// Command fios-server runs the fios API server.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"

	"github.com/mguilarducci/fios/internal/logging"
)

// main only calls run. Everything else, every deferred call included, lives
// in run or the functions it calls, so deferred work always runs. Once run can
// fail, main exits with status 1 on its error, which run will have logged.
func main() {
	run(os.Stdout)
}

// run logs to out and serves until the process receives SIGINT or SIGTERM.
// It first sets zerolog's time field format to RFC 3339 with nanoseconds, the
// only zerolog global the project sets.
func run(out io.Writer) {
	zerolog.TimeFieldFormat = time.RFC3339Nano //nolint:forbidigo // the one zerolog global, set once at startup (ADR 0004).

	logger := logging.New(out)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serve(ctx, logger)
}

// serve logs that the server started, blocks until ctx is done, then logs
// that it stopped.
func serve(ctx context.Context, logger *zerolog.Logger) {
	logger.Info().Msg("fios-server started")

	<-ctx.Done()

	logger.Info().Msg("fios-server stopped")
}
