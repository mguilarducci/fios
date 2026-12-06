package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mguilarducci/fios/internal/fio"
	"github.com/mguilarducci/fios/internal/fio/postgres/internal/sqlc"
)

// Store is a [fio.Store] backed by a Postgres pool.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns a Store that stores Fios in the database behind pool,
// which must have every migration applied.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Create takes the next Number of the one sequence all Fios share, runs
// build with it and inserts the Fio build returns, all in one transaction.
// Any error, build's included, rolls the transaction back, which returns the
// Number, so a failed create leaves no gap, and comes back wrapped.
func (s *Store) Create(ctx context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	var f fio.Fio

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		number, err := q.NextNumber(ctx)
		if err != nil {
			return fmt.Errorf("take next number: %w", err)
		}

		f, err = build(number)
		if err != nil {
			return err
		}

		err = q.CreateFio(ctx, sqlc.CreateFioParams{
			ID:       f.ID,
			Number:   f.Number,
			Title:    f.Title,
			Body:     f.Body,
			Priority: f.Priority,
			Phase:    f.Phase,
			AuthorID: f.AuthorID,
		})
		if err != nil {
			return fmt.Errorf("insert fio: %w", err)
		}

		return nil
	})
	if err != nil {
		return fio.Fio{}, fmt.Errorf("postgres: %w", err)
	}

	return f, nil
}
