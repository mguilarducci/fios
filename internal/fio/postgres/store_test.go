package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
	"github.com/mguilarducci/fios/internal/fio/postgres"
	"github.com/mguilarducci/fios/internal/migrations/migrationstest"
)

// someAuthorID returns a valid Author ID.
func someAuthorID() uuid.UUID {
	return uuid.MustParse("0192f0c1-7e2a-7b3c-8d4e-5f6a7b8c9d0e")
}

// newService returns a Service that stores Fios in a Store on pool and
// discards its log lines.
func newService(pool *pgxpool.Pool) *fio.Service {
	logger := zerolog.Nop()

	return fio.NewService(&logger, postgres.NewStore(pool))
}

// readFio reads the stored Fio with the given ID straight from the table.
func readFio(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id fio.ID) fio.Fio {
	t.Helper()

	var f fio.Fio

	err := pool.QueryRow(ctx,
		"SELECT id, number, title, body, priority, phase, status, author_id FROM fio WHERE id = $1", id,
	).Scan(&f.ID, &f.Number, &f.Title, &f.Body, &f.Priority, &f.Phase, &f.Status, &f.AuthorID)
	require.NoError(t, err)

	return f
}

func TestCreateStoresTheFio(t *testing.T) {
	t.Parallel()

	pool := migrationstest.NewPool(t)
	got, err := newService(pool).Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	stored := readFio(t.Context(), t, pool, got.ID)

	assert.False(t, got.ID.IsEmpty())
	assert.Equal(t, got, stored)
	assert.Equal(t, fio.Fio{
		ID:       got.ID,
		Number:   1,
		Title:    "a title",
		Body:     "a body",
		Priority: fio.PriorityHigh,
		Status:   fio.StatusOpen,
		Phase:    fio.PhaseBacklog,
		AuthorID: someAuthorID(),
	}, stored)
}

func TestCreateNumbersFromOneUpward(t *testing.T) {
	t.Parallel()

	service := newService(migrationstest.NewPool(t))

	for want := 1; want <= 3; want++ {
		got, err := service.Create(t.Context(), "a title", "", fio.PriorityNone, someAuthorID())
		require.NoError(t, err)
		assert.Equal(t, want, got.Number)
	}
}

func TestCreateConcurrentlyGivesDistinctNumbers(t *testing.T) {
	t.Parallel()

	const creates = 50

	service := newService(migrationstest.NewPool(t))

	var (
		wg      sync.WaitGroup
		numbers [creates]int
		errs    [creates]error
	)

	for i := range creates {
		wg.Go(func() {
			f, err := service.Create(t.Context(), "a title", "", fio.PriorityNone, someAuthorID())
			numbers[i], errs[i] = f.Number, err
		})
	}

	wg.Wait()

	require.NoError(t, errors.Join(errs[:]...))

	want := make([]int, creates)
	for i := range want {
		want[i] = i + 1
	}

	assert.ElementsMatch(t, want, numbers[:])
}

func TestCreateInvalidFioStoresNothingAndKeepsTheNumber(t *testing.T) {
	t.Parallel()

	pool := migrationstest.NewPool(t)
	service := newService(pool)

	first, err := service.Create(t.Context(), "a title", "", fio.PriorityNone, someAuthorID())
	require.NoError(t, err)

	_, err = service.Create(t.Context(), " ", "", fio.PriorityNone, someAuthorID())
	require.ErrorIs(t, err, fio.ErrBlankTitle)

	next, err := service.Create(t.Context(), "a title", "", fio.PriorityNone, someAuthorID())
	require.NoError(t, err)

	assert.Equal(t, first.Number+1, next.Number)

	var stored int

	err = pool.QueryRow(t.Context(), "SELECT count(*) FROM fio").Scan(&stored)
	require.NoError(t, err)
	assert.Equal(t, 2, stored)
}
