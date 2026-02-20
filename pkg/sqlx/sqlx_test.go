package sqlx_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	pkgsqlx "github.com/ynwahid/url-shortener/pkg/sqlx"
)

type link struct {
	ID  int64  `db:"id"`
	URL string `db:"url"`
}

func newTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db, err := sqlx.Connect("sqlite3", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	t.Cleanup(func() {
		_ = db.Close()
	})

	_, err = db.Exec(`CREATE TABLE links (id INTEGER PRIMARY KEY, url TEXT NOT NULL)`)
	require.NoError(t, err)

	_, err = db.Exec(
		`INSERT INTO links(id, url) VALUES (?, ?), (?, ?), (?, ?)`,
		1, "https://example1.com",
		2, "https://example2.com",
		3, "https://example3.com",
	)
	require.NoError(t, err)

	return db
}

func TestSQLXDB_GetContext(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		args    []any
		want    link
		wantErr bool
	}{
		{
			name:    "not_found",
			query:   `SELECT id, url FROM links WHERE id = ?`,
			args:    []any{99},
			wantErr: true,
		},
		{
			name:    "success",
			query:   `SELECT id, url FROM links WHERE id = ?`,
			args:    []any{1},
			wantErr: false,
			want: link{
				ID:  1,
				URL: "https://example1.com",
			},
		},
	}
	db := newTestDB(t)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := pkgsqlx.NewSQLXDB()
			var got link
			err := s.GetContext(
				context.Background(),
				db,
				&got,
				test.query,
				test.args...,
			)

			if test.wantErr {
				require.ErrorIs(t, err, sql.ErrNoRows)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestSQLXDB_SelectContext(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		args    []any
		want    []link
		wantErr bool
	}{
		{
			name:  "success",
			query: `SELECT id, url FROM links WHERE id IN (?, ?) ORDER BY id`,
			args:  []any{1, 2},
			want: []link{
				{
					ID:  1,
					URL: "https://example1.com",
				},
				{
					ID:  2,
					URL: "https://example2.com",
				},
			},
			wantErr: false,
		},
		{
			name:    "not_found_returns_empty_slice",
			query:   `SELECT id, url FROM links WHERE id > ? ORDER BY id`,
			args:    []any{100},
			want:    nil,
			wantErr: false,
		},
	}
	db := newTestDB(t)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := pkgsqlx.NewSQLXDB()
			var got []link
			err := s.SelectContext(
				context.Background(),
				db,
				&got,
				test.query,
				test.args...,
			)

			if test.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestSQLXDB_ExecContext(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		args    []any
		want    int64
		wantErr bool
	}{
		{
			name:    "insert_success",
			query:   `INSERT INTO links(id, url) VALUES (?, ?)`,
			args:    []any{10, "https://example10.com"},
			want:    1,
			wantErr: false,
		},
		{
			name:    "exec_error",
			query:   `INSRT INTO links(id, url) VALUES (?, ?)`,
			args:    []any{11, "https://example11.com"},
			wantErr: true,
		},
	}
	db := newTestDB(t)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := pkgsqlx.NewSQLXDB()
			got, err := s.ExecContext(
				context.Background(),
				db,
				test.query,
				test.args...,
			)

			if test.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			affected, err := got.RowsAffected()
			require.NoError(t, err)
			require.Equal(t, test.want, affected)
		})
	}
}
