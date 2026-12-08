package handlers

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// The download must include rows still sitting in the WAL. Copying the
// main .db file misses them; VACUUM INTO reads the whole database.
func TestSnapshotSQLiteDB_IncludesRowsStillInWAL(t *testing.T) {
	t.Parallel()

	dbPath := filepath.Join(t.TempDir(), "wal.db")
	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	defer db.Close()

	for _, stmt := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA wal_autocheckpoint = 0",
		"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)",
		"INSERT INTO t (v) VALUES ('uncheckpointed')",
	} {
		_, err := db.Exec(stmt)
		require.NoErrorf(t, err, "exec: %s", stmt)
	}

	wal, err := os.Stat(dbPath + "-wal")
	require.NoError(t, err)
	require.Greater(t, wal.Size(), int64(0), "test setup: the row must be in the WAL")

	snapshot, err := snapshotSQLiteDB(db, t.TempDir())
	require.NoError(t, err)
	defer os.Remove(snapshot)

	copyDB, err := sql.Open("sqlite", snapshot)
	require.NoError(t, err)
	defer copyDB.Close()

	var v string
	require.NoError(t, copyDB.QueryRow(`SELECT v FROM t WHERE id = 1`).Scan(&v))
	assert.Equal(t, "uncheckpointed", v)
}
