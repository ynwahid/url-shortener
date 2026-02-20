package sqlx

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

//go:generate mockgen -source=types.go -destination=types_mock.go -package=sqlx

// QueryerContext is implemented by *sqlx.DB and *sqlx.Tx.
type QueryerContext interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryxContext(ctx context.Context, query string, args ...any) (*sqlx.Rows, error)
	QueryRowxContext(ctx context.Context, query string, args ...any) *sqlx.Row
}

// ExecerContext is implemented by *sqlx.DB and *sqlx.Tx.
type ExecerContext interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// DBTX is the narrow dependency repositories should use for query execution.
// Both *sqlx.DB and *sqlx.Tx satisfy this interface.
type DBTX interface {
	QueryerContext
	ExecerContext
	GetContext(ctx context.Context, dest any, query string, args ...any) error
	SelectContext(ctx context.Context, dest any, query string, args ...any) error
}

// Provider wraps sqlx package-level helpers to keep repositories mockable.
type Provider interface {
	GetContext(ctx context.Context, q QueryerContext, dest any, query string, args ...any) error
	SelectContext(ctx context.Context, q QueryerContext, dest any, query string, args ...any) error
	ExecContext(ctx context.Context, e ExecerContext, query string, args ...any) (sql.Result, error)
}

// SQLXDB implements some sqlx functions.
type SQLXDB struct {
}

// Ensure SQLXDB remains a Provider implementation.
var _ Provider = (*SQLXDB)(nil)
