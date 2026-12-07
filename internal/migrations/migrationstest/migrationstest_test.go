package migrationstest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/migrations/migrationstest"
)

func TestNewPoolReturnsAMigratedDatabase(t *testing.T) {
	t.Parallel()

	pool := migrationstest.NewPool(t)

	var last int64
	err := pool.QueryRow(t.Context(),
		"INSERT INTO fio_number (last) VALUES (1) RETURNING last").Scan(&last)
	require.NoError(t, err)
	assert.Equal(t, int64(1), last)
}

func TestNewPoolIsolatesParallelTests(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"first", "second", "third", "fourth"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pool := migrationstest.NewPool(t)

			_, err := pool.Exec(t.Context(), "INSERT INTO fio_number (last) VALUES (1)")
			require.NoError(t, err)

			var rows int
			err = pool.QueryRow(t.Context(), "SELECT count(*) FROM fio_number").Scan(&rows)
			require.NoError(t, err)
			assert.Equal(t, 1, rows, "sees only its own row")
		})
	}
}

func TestNewPoolDropsTheDatabaseAfterTheTest(t *testing.T) { //nolint:tparallel // the subtest must end, dropping its database, before the check.
	t.Parallel()

	var name string

	t.Run("test", func(t *testing.T) {
		name = migrationstest.NewPool(t).Config().ConnConfig.Database
	})
	require.NotEmpty(t, name)

	pool := migrationstest.NewPool(t)

	var exists bool
	err := pool.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists)
	require.NoError(t, err)
	assert.False(t, exists, "database %s still exists", name)
}
