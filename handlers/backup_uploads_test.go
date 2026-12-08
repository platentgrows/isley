package handlers

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func zipWithUploads(t *testing.T, entries map[string]string) *zip.Reader {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range entries {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	return zr
}

func TestExtractUploads_SwapsInOnlyAfterSuccess(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	uploads := filepath.Join(dir, "uploads")
	require.NoError(t, os.MkdirAll(uploads, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(uploads, "old.txt"), []byte("old"), 0o644))

	files, err := extractUploads(
		zipWithUploads(t, map[string]string{"uploads/plants/new.txt": "new"}),
		uploads, 100,
	)
	require.NoError(t, err)
	assert.Equal(t, 1, files)

	got, err := os.ReadFile(filepath.Join(uploads, "plants", "new.txt"))
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
	assert.NoFileExists(t, filepath.Join(uploads, "old.txt"), "the old tree is replaced")
	assert.NoDirExists(t, uploads+".tmp")
	assert.NoDirExists(t, uploads+".old")
}

func TestExtractUploads_OverLimitKeepsOldTree(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	uploads := filepath.Join(dir, "uploads")
	require.NoError(t, os.MkdirAll(uploads, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(uploads, "old.txt"), []byte("old"), 0o644))

	_, err := extractUploads(
		zipWithUploads(t, map[string]string{"uploads/big.txt": "0123456789"}),
		uploads, 5,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "api_backup_extract_too_large")

	got, err := os.ReadFile(filepath.Join(uploads, "old.txt"))
	require.NoError(t, err)
	assert.Equal(t, "old", string(got), "a rejected extraction must keep the existing photos")
	assert.NoFileExists(t, filepath.Join(uploads, "big.txt"))
	assert.NoDirExists(t, uploads+".tmp")
}

func TestExtractUploads_RejectsPathTraversal(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	uploads := filepath.Join(dir, "uploads")
	require.NoError(t, os.MkdirAll(uploads, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(uploads, "old.txt"), []byte("old"), 0o644))

	_, err := extractUploads(
		zipWithUploads(t, map[string]string{"uploads/../escape.txt": "escaped"}),
		uploads, 100,
	)
	require.Error(t, err)
	assert.NoFileExists(t, filepath.Join(dir, "escape.txt"))
	assert.FileExists(t, filepath.Join(uploads, "old.txt"))
}
