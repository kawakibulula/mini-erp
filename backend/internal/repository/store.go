package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound          = errors.New("record not found")
	ErrDuplicateSKU      = errors.New("duplicate SKU")
	ErrProductReferenced = errors.New("product has references")
)

type database interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// Queries can use either the pool or a single transaction.
type Queries struct {
	db database
}

type Store struct {
	*Queries
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{Queries: &Queries{db: pool}, pool: pool}
}

func (s *Store) WithinTransaction(ctx context.Context, run func(*Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return run(&Queries{db: tx})
	})
}

func productWriteError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var detail *pgconn.PgError
	if errors.As(err, &detail) {
		switch detail.Code {
		case "23505":
			return ErrDuplicateSKU
		case "23503":
			return ErrProductReferenced
		}
	}
	return err
}
