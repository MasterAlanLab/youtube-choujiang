// Package repo provides the same typed queries for both database engines.
package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	p "giveaway/db/generated/postgres"
	s "giveaway/db/generated/sqlite"

	"github.com/jackc/pgx/v5/pgconn"
)

//go:generate python3 ../../scripts/repo-adapter.py
//go:generate gofmt -w postgres.go

type Queries = s.Querier

type Store struct {
	pool   *sql.DB
	driver string
	Queries
}

func New(pool *sql.DB, driver string) *Store {
	return &Store{pool: pool, driver: driver, Queries: queries(pool, driver)}
}

func queries(db s.DBTX, driver string) Queries {
	if driver == "postgres" {
		return postgresAdapter{p.New(db)}
	}
	return s.New(db)
}

func (s *Store) Atomic(ctx context.Context, fn func(Queries) error) error {
	for attempt := range 4 {
		err := s.atomicOnce(ctx, fn)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || (pg.Code != "40001" && pg.Code != "40P01") || attempt == 3 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 10 * time.Millisecond):
		}
	}
	return nil
}

func (s *Store) atomicOnce(ctx context.Context, fn func(Queries) error) error {
	tx, err := s.pool.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(queries(tx, s.driver)); err != nil {
		return err
	}
	return tx.Commit()
}
