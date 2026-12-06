// Package migrations owns every migration of the database: one ordered
// sequence of SQL files for all domains, embedded in the binary and applied
// with goose.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// files holds the migrations.
//
//go:embed *.sql
var files embed.FS //nolint:grouper // gofumpt ungroups a lone declaration.

// Files returns the embedded migration files, for the test helper and for
// tooling; application code applies them with [Migrate]. There is one goose
// SQL file per migration, numbered 00001_ upward, each with an Up and a Down
// section.
func Files() fs.FS {
	return files
}

// Migrate applies every pending migration to the database behind pool, each
// in its own transaction, while holding a Postgres session advisory lock, so
// concurrent callers never apply the same migration twice. goose writes to
// logger only in verbose mode, which stays off, so it is silent; a failure
// reaches the log through the error. It returns an error when a migration fails; the migrations applied
// before it stay applied.
func Migrate(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	// Closing db does not close pool.
	db := stdlib.OpenDBFromPool(pool)

	return errors.Join(up(ctx, db, logger), db.Close())
}

// up applies every pending migration to db.
func up(ctx context.Context, db *sql.DB, logger *slog.Logger) error {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("migrate: create session locker: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, files,
		goose.WithSessionLocker(locker),
		goose.WithSlog(logger),
	)
	if err != nil {
		return fmt.Errorf("migrate: create provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	return nil
}
