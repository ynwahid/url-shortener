package pgsql

import (
	"context"
	"database/sql"

	dbx "github.com/ynwahid/url-shortener/pkg/sqlx"
)

//go:generate mockgen -source=types.go -destination=types_mock.go -package=pgsql

// PostgresProvider defines the minimal PostgreSQL operations
// used by repositories.
type PostgresProvider interface {
	GetContext(ctx context.Context, q dbx.QueryerContext, dest any, query string, args ...any) error
	SelectContext(ctx context.Context, q dbx.QueryerContext, dest any, query string, args ...any) error
	ExecContext(ctx context.Context, e dbx.ExecerContext, query string, args ...any) (sql.Result, error)
}

// Repository holds the PostgreSQL provider and connection
// used by pgsql repositories.
type Repository struct {
	db   PostgresProvider
	conn dbx.DBTX
}
