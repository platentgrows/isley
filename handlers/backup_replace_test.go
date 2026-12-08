package handlers

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplaceSQLiteFile_ReplacesAndDropsStaleWAL(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dbFile := filepath.Join(dir, "isley.db")
	require.NoError(t, os.WriteFile(dbFile, []byte("old"), 0o644))
	require.NoError(t, os.WriteFile(dbFile+"-wal", []byte("stale"), 0o644))
	require.NoError(t, os.WriteFile(dbFile+"-shm", []byte("stale"), 0o644))

	require.NoError(t, replaceSQLiteFile(dbFile, bytes.NewReader([]byte("new"))))

	got, err := os.ReadFile(dbFile)
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
	assert.NoFileExists(t, dbFile+"-wal")
	assert.NoFileExists(t, dbFile+"-shm")
	assert.NoFileExists(t, dbFile+".tmp")
}

func TestReplaceSQLiteFile_FailedWriteKeepsOldDatabase(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dbFile := filepath.Join(dir, "isley.db")
	require.NoError(t, os.WriteFile(dbFile, []byte("old"), 0o644))

	// Make the temp path unusable so the write fails before the rename.
	require.NoError(t, os.Mkdir(dbFile+".tmp", 0o755))

	require.Error(t, replaceSQLiteFile(dbFile, bytes.NewReader([]byte("new"))))

	got, err := os.ReadFile(dbFile)
	require.NoError(t, err)
	assert.Equal(t, "old", string(got), "the old database must survive a failed write")
}
