package sqlx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewSQLXDB(t *testing.T) {
	got := NewSQLXDB()

	require.NotNil(t, got)
	var _ Provider = got
}
