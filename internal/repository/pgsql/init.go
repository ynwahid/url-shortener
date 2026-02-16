package pgsql

import dbx "github.com/ynwahid/url-shortener/pkg/sqlx"

// NewRepository initializes a PostgreSQL repository with a mockable provider
// and a DB/Tx execution handle.
func NewRepository(conn dbx.DBTX) *Repository {
	return &Repository{
		db:   dbx.NewSQLXDB(),
		conn: conn,
	}
}
