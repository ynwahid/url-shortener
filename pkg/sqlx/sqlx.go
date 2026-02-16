package sqlx

import (
	"context"
	"database/sql"

	stdsqlx "github.com/jmoiron/sqlx"
)

// GetContext proxies sqlx.GetContext.
// It queries a single row from q and scans into dest, returning sql.ErrNoRows
// when the query yields no row.
func (s *SQLXDB) GetContext(ctx context.Context, q QueryerContext, dest any, query string, args ...any) error {
	return stdsqlx.GetContext(ctx, q, dest, query, args...)
}

// SelectContext proxies sqlx.SelectContext.
// It queries multiple rows from q, scans them into dest (slice), and closes rows.
func (s *SQLXDB) SelectContext(ctx context.Context, q QueryerContext, dest any, query string, args ...any) error {
	return stdsqlx.SelectContext(ctx, q, dest, query, args...)
}

// ExecContext executes a non-SELECT query through e and returns sql.Result.
func (s *SQLXDB) ExecContext(ctx context.Context, e ExecerContext, query string, args ...any) (sql.Result, error) {
	return e.ExecContext(ctx, query, args...)
}
