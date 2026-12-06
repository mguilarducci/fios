// Package migrationstest gives each test its own fully migrated Postgres
// database, cloned from a template database.
//
// Connections use the libpq PG* environment variables, as the server does.
// A test that cannot reach Postgres fails; it is never skipped.
package migrationstest

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	"github.com/mguilarducci/fios/internal/migrations"
)

const (
	// templateLockID is the Postgres advisory lock that serializes building
	// the template database across test processes: go test runs each
	// package in a process of its own, at the same time.
	templateLockID int64 = 0x66696f735f746c // "fios_tl"
)

// template builds the template database once per process and returns
// its name, or the error that every test of the process then fails with.
var template = sync.OnceValues(func() (string, error) { //nolint:grouper // gofumpt ungroups a lone declaration.
	// The template outlives the test that happens to build it, so it is
	// not built with that test's context.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	return buildTemplate(ctx)
})

// NewPool returns a pool connected to a new database that has every
// migration applied and that no other test uses. Cleanup closes the pool and
// drops the database.
//
// The first call in a process builds a template database named after a hash
// of the migration files, unless one with that name already exists, and
// every call clones it, so a test never waits for the migrations to run
// again.
func NewPool(t testing.TB) *pgxpool.Pool {
	t.Helper()

	tpl, err := template()
	if err != nil {
		t.Fatalf("migrationstest: build template database: %v", err)
	}

	name := "test_" + strings.ToLower(rand.Text())

	err = exec(t.Context(), "CREATE DATABASE "+quote(name)+" TEMPLATE "+quote(tpl))
	if err != nil {
		t.Fatalf("migrationstest: %v", err)
	}

	// t.Context is already canceled when cleanup runs.
	cleanupCtx := context.WithoutCancel(t.Context())

	pool, err := connect(t.Context(), name)
	if err != nil {
		t.Fatalf("migrationstest: %v", errors.Join(err, drop(cleanupCtx, name)))
	}

	t.Cleanup(func() {
		pool.Close()

		if err := drop(cleanupCtx, name); err != nil {
			t.Errorf("migrationstest: %v", err)
		}
	})

	return pool
}

// buildTemplate returns the name of the template database for the current
// migration files, building it first when it does not exist yet.
func buildTemplate(ctx context.Context) (string, error) {
	hash, err := hashFiles(migrations.Files())
	if err != nil {
		return "", err
	}

	tpl := "tpl_" + hash

	// This connection holds the advisory lock in a transaction. CREATE
	// DATABASE cannot run in a transaction, so exec runs the statements that
	// build the template on connections of their own.
	conn, err := pgx.Connect(ctx, "")
	if err != nil {
		return "", fmt.Errorf("connect: %w", err)
	}

	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		return buildLocked(ctx, tx, tpl, "tmp_"+hash)
	})

	return tpl, errors.Join(err, conn.Close(ctx))
}

// buildLocked builds the template database tpl, unless it exists, while
// holding the advisory lock in tx.
func buildLocked(ctx context.Context, tx pgx.Tx, tpl, tmp string) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", templateLockID); err != nil {
		return fmt.Errorf("lock: %w", err)
	}

	// Another process may have built it while this one waited.
	var exists bool

	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", tpl).Scan(&exists)
	if err != nil {
		return fmt.Errorf("look up database %s: %w", tpl, err)
	}

	if exists {
		return nil
	}

	return build(ctx, tpl, tmp)
}

// build builds the template database tpl in the database tmp, which it
// renames to tpl only once fully migrated, so no process ever clones a
// half-built template.
func build(ctx context.Context, tpl, tmp string) error {
	// A previous run may have stopped halfway through a build.
	if err := drop(ctx, tmp); err != nil {
		return err
	}

	if err := exec(ctx, "CREATE DATABASE "+quote(tmp)); err != nil {
		return err
	}

	if err := migrate(ctx, tmp); err != nil {
		return err
	}

	return exec(ctx, "ALTER DATABASE "+quote(tmp)+" RENAME TO "+quote(tpl))
}

// migrate applies every migration to the database name, then closes every
// connection to it: Postgres refuses to rename or clone a database that has
// open connections.
func migrate(ctx context.Context, name string) error {
	pool, err := connect(ctx, name)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := migrations.Migrate(ctx, pool, slog.New(zerolog.NewSlogHandler(zerolog.Nop()))); err != nil {
		return fmt.Errorf("migrate database %s: %w", name, err)
	}

	return nil
}

// hashFiles returns a hex digest of the names and contents of the migration
// files in fsys, short enough to keep a database name within Postgres's
// 63-byte limit.
func hashFiles(fsys fs.FS) (string, error) {
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return "", fmt.Errorf("list migration files: %w", err)
	}

	h := sha256.New()

	for _, name := range names {
		content, err := fs.ReadFile(fsys, name)
		if err != nil {
			return "", fmt.Errorf("read migration file: %w", err)
		}

		// The NUL bytes keep a name and its contents from running together.
		h.Write([]byte(name + "\x00"))
		h.Write(content)
		h.Write([]byte("\x00"))
	}

	return hex.EncodeToString(h.Sum(nil))[:32], nil
}

// connect returns a pool connected to the database name with the PG*
// environment variables.
func connect(ctx context.Context, name string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, fmt.Errorf("parse PG* environment: %w", err)
	}

	cfg.ConnConfig.Database = name

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}

// exec runs the statement sql on a new connection to the default database
// of the PG* environment variables, outside any transaction, then closes it.
func exec(ctx context.Context, sql string) error {
	conn, err := pgx.Connect(ctx, "")
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	_, err = conn.Exec(ctx, sql)
	if err != nil {
		err = fmt.Errorf("%s: %w", sql, err)
	}

	if closeErr := conn.Close(ctx); closeErr != nil {
		err = errors.Join(err, fmt.Errorf("close connection: %w", closeErr))
	}

	return err
}

// drop drops the database name, closing any connection still open to it.
func drop(ctx context.Context, name string) error {
	return exec(ctx, "DROP DATABASE IF EXISTS "+quote(name)+" WITH (FORCE)")
}

// quote quotes name as an SQL identifier.
func quote(name string) string {
	return pgx.Identifier{name}.Sanitize()
}
