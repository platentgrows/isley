package handlers

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCopyUploadToTemp_StreamsToDisk(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path, err := copyUploadToTemp(strings.NewReader("backup-bytes"), 100, dir)
	require.NoError(t, err)
	defer os.Remove(path)

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "backup-bytes", string(got))
}

func TestCopyUploadToTemp_RejectsOversizeAndCleansUp(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	_, err := copyUploadToTemp(strings.NewReader("too-long"), 3, dir)
	require.ErrorIs(t, err, errUploadTooLarge)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries, "a rejected upload must not leave a temp file behind")
}
