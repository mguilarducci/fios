// Command fios-server runs the fios API server.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/rs/zerolog"

	"github.com/mguilarducci/fios/internal/api"
	"github.com/mguilarducci/fios/internal/fio"
	"github.com/mguilarducci/fios/internal/fio/postgres"
	"github.com/mguilarducci/fios/internal/logging"
	"github.com/mguilarducci/fios/internal/migrations"
)

const (
	// address is where the server listens until configuration exists.
	address = ":8080"

	// pingTimeout bounds how long startup waits for the database to answer.
	pingTimeout = 5 * time.Second
)

// main only calls run and exits with status 1 when run fails, which run has
// already logged. Everything else, every deferred call included, lives in run
// or the functions it calls, so deferred work always runs.
func main() {
	if err := run(os.Stdout); err != nil {
		os.Exit(1)
	}
}

// run logs to out and serves the API until the process receives SIGINT or
// SIGTERM. It logs the error it returns, once.
func run(out io.Writer) error {
	zerolog.TimeFieldFormat = time.RFC3339Nano //nolint:forbidigo // the one zerolog global, set once at startup (ADR 0004).

	logger := logging.New(out)

	if err := serve(logger); err != nil {
		logger.Error().Err(err).Msg("fios-server failed")

		return err
	}

	logger.Info().Msg("fios-server stopped")

	return nil
}

// serve connects to the database named by the standard PG* environment
// variables, applies the migrations and serves the API on address until the
// process receives SIGINT or SIGTERM. Echo then drains in-flight requests
// before serve closes the pool and returns.
func serve(logger *zerolog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slogger := slog.New(zerolog.NewSlogHandler(*logger))

	// An empty connection string makes pgx read the PG* variables itself.
	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		return fmt.Errorf("create the database pool: %w", err)
	}
	// Deferred before Echo starts, so it runs after the graceful shutdown.
	defer pool.Close()

	err = ping(ctx, pool)
	if err != nil {
		return err
	}

	err = migrations.Migrate(ctx, pool, slogger)
	if err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}

	e, err := api.New(slogger, fio.NewService(logger, postgres.NewStore(pool)))
	if err != nil {
		return fmt.Errorf("build the API: %w", err)
	}

	err = echo.StartConfig{Address: address, HideBanner: true}.Start(ctx, e)
	if err != nil {
		return fmt.Errorf("serve the API: %w", err)
	}

	return nil
}

// ping checks that the database answers within pingTimeout.
func ping(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping the database: %w", err)
	}

	return nil
}
