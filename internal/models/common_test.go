package models

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

func newTestStore(t *testing.T) *DBStore {
	t.Helper()

	store, err := OpenTest()
	require.NoError(t, err)

	return store
}
