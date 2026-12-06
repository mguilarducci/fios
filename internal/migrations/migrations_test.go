package migrations_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
	"github.com/mguilarducci/fios/internal/migrations"
	"github.com/mguilarducci/fios/internal/migrations/migrationstest"
)

// discard returns the slog logger the tests pass to Migrate.
func discard() *slog.Logger {
	return slog.New(zerolog.NewSlogHandler(zerolog.Nop()))
}

// revertAll reverts every migration applied to the database behind pool.
func revertAll(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	db := stdlib.OpenDBFromPool(pool)

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files(), goose.WithSlog(discard()))
	require.NoError(t, err)

	_, err = provider.DownTo(ctx, 0)
	require.NoError(t, err)
	require.NoError(t, db.Close())
}

// tableExists reports whether the table name exists in the database behind
// pool.
func tableExists(ctx context.Context, t *testing.T, pool *pgxpool.Pool, name string) bool {
	t.Helper()

	var exists bool
	err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists)
	require.NoError(t, err)

	return exists
}

func TestMigrateAppliesRevertsAndReappliesEveryMigration(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	pool := migrationstest.NewPool(t)

	revertAll(ctx, t, pool)
	assert.False(t, tableExists(ctx, t, pool, "fio"), "fio after revert")
	assert.False(t, tableExists(ctx, t, pool, "fio_number"), "fio_number after revert")

	require.NoError(t, migrations.Migrate(ctx, pool, discard()))
	assert.True(t, tableExists(ctx, t, pool, "fio"), "fio after reapply")
	assert.True(t, tableExists(ctx, t, pool, "fio_number"), "fio_number after reapply")
}

func TestMigrateTwiceIsANoOp(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	pool := migrationstest.NewPool(t)

	_, err := pool.Exec(ctx, "INSERT INTO fio_number (last) VALUES (7)")
	require.NoError(t, err)

	require.NoError(t, migrations.Migrate(ctx, pool, discard()))

	var last int64
	require.NoError(t, pool.QueryRow(ctx, "SELECT last FROM fio_number").Scan(&last))
	assert.Equal(t, int64(7), last, "data survives a second Migrate")
}

func TestConcurrentMigratesApplyEachMigrationOnce(t *testing.T) {
	t.Parallel()

	const callers = 2

	ctx := t.Context()
	pool := migrationstest.NewPool(t)

	revertAll(ctx, t, pool)

	// Holding goose's version table stops every caller that gets that far,
	// so the callers contend for the migrations at the same moment instead
	// of whenever their goroutines happen to run. Without the advisory lock,
	// they all read the same version and apply the first migration together.
	block, err := pool.Begin(ctx)
	require.NoError(t, err)

	// A failure before the Rollback below would leave block holding a
	// connection, and closing the pool would then wait forever. Cleanups run
	// last in, first out, so this one runs before the pool closes.
	t.Cleanup(func() {
		if rbErr := block.Rollback(context.WithoutCancel(ctx)); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			t.Errorf("roll back the version table lock: %v", rbErr)
		}
	})
	_, err = block.Exec(ctx, "LOCK TABLE goose_db_version IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)

	errs := make(chan error, callers)

	for range callers {
		go func() { errs <- migrations.Migrate(ctx, pool, discard()) }()
	}

	waitForLockWaiter(ctx, t, pool)
	require.NoError(t, block.Rollback(ctx))

	for range callers {
		require.NoError(t, <-errs)
	}

	assert.True(t, tableExists(ctx, t, pool, "fio"), "fio after concurrent migrates")

	rows, err := pool.Query(ctx, "SELECT version_id FROM goose_db_version GROUP BY version_id HAVING count(*) > 1")
	require.NoError(t, err)

	twice, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	require.NoError(t, err)
	assert.Empty(t, twice, "versions applied more than once")
}

// waitForLockWaiter waits until a session waits for a lock in the database
// behind pool, then gives the other callers time to reach theirs.
func waitForLockWaiter(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	require.Eventually(t, func() bool {
		var waiting bool
		err := pool.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1 FROM pg_locks
			  WHERE NOT granted AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
			)`).Scan(&waiting)

		return err == nil && waiting
	}, 10*time.Second, 10*time.Millisecond)

	time.Sleep(200 * time.Millisecond)
}

func TestMigrateFailsAndLeavesNoPartialMigration(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	pool := migrationstest.NewPool(t)

	revertAll(ctx, t, pool)

	// Makes the last statement of the first migration fail.
	_, err := pool.Exec(ctx, "CREATE TABLE fio_number (taken boolean)")
	require.NoError(t, err)

	require.Error(t, migrations.Migrate(ctx, pool, discard()))
	assert.False(t, tableExists(ctx, t, pool, "fio"), "fio is rolled back with the failed migration")
}

func TestGeneratedStatusAgreesWithPhase(t *testing.T) {
	t.Parallel()

	phases := []fio.Phase{
		fio.PhaseBacklog,
		fio.PhaseTodo,
		fio.PhaseInProgress,
		fio.PhaseReview,
		fio.PhaseDone,
		fio.PhaseCanceled,
	}

	ctx := t.Context()
	pool := migrationstest.NewPool(t)

	for i, phase := range phases {
		var status fio.Status

		err := pool.QueryRow(ctx, `
			INSERT INTO fio (id, number, title, body, priority, phase, author_id)
			VALUES ($1, $2, 'Title', '', 'none', $3, $4)
			RETURNING status`,
			uuid.New(), i+1, phase, uuid.New(),
		).Scan(&status)
		require.NoError(t, err, "insert in phase %s", phase)
		assert.Equal(t, phase.Status(), status, "status of phase %s", phase)
	}
}

func TestStatusCannotBeWrittenDirectly(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	pool := migrationstest.NewPool(t)

	_, err := pool.Exec(ctx, `
		INSERT INTO fio (id, number, title, body, priority, phase, status, author_id)
		VALUES ($1, 1, 'Title', '', 'none', 'done', 'open', $2)`,
		uuid.New(), uuid.New())
	require.Error(t, err, "insert with status")

	_, err = pool.Exec(ctx, `
		INSERT INTO fio (id, number, title, body, priority, phase, author_id)
		VALUES ($1, 1, 'Title', '', 'none', 'done', $2)`,
		uuid.New(), uuid.New())
	require.NoError(t, err)

	_, err = pool.Exec(ctx, "UPDATE fio SET status = 'open'")
	require.Error(t, err, "update of status")
}
