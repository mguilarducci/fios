// Package postgres stores Fios in Postgres. Its data access code is generated
// by sqlc from the queries in the queries directory into an internal package,
// so only this adapter runs them.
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
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

// NewStore returns a Store that stores Fios in the database behind pool,
// which must have every migration applied.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, queries: sqlc.New(pool)}
}

// Create takes the next Number of the one sequence all Fios share, runs
// build with it and inserts the Fio build returns, all in one transaction.
// Any error rolls the transaction back, which returns the Number, so a
// failed create leaves no gap. build's error is returned as is; database
// errors are wrapped.
func (s *Store) Create(ctx context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	var (
		f        fio.Fio
		errBuild error
	)

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)

		number, err := q.NextNumber(ctx)
		if err != nil {
			return fmt.Errorf("take next number: %w", err)
		}

		f, errBuild = build(int(number))
		if errBuild != nil {
			return errBuild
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

	switch {
	case errBuild != nil:
		return fio.Fio{}, errBuild
	case err != nil:
		return fio.Fio{}, fmt.Errorf("postgres: %w", err)
	default:
		return f, nil
	}
}
