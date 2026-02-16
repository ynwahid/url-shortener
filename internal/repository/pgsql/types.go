package pgsql

import (
	"context"
	"database/sql"

	dbx "github.com/ynwahid/url-shortener/pkg/sqlx"
)

type PostgresProvider interface {
	GetContext(ctx context.Context, q dbx.QueryerContext, dest any, query string, args ...any) error
	SelectContext(ctx context.Context, q dbx.QueryerContext, dest any, query string, args ...any) error
	ExecContext(ctx context.Context, e dbx.ExecerContext, query string, args ...any) (sql.Result, error)
}

// Repository is a struct which contains
// pgsql repository.
// It wraps some interfaces which are
// needed to communicate with PostgreSQL.
type Repository struct {
	db   PostgresProvider
	conn dbx.DBTX
}
