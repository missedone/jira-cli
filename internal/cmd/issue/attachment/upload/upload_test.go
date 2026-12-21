package upload

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePathsRejectsUnreadableFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file mode bits do not deny reads on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	dir := t.TempDir()
	ok := filepath.Join(dir, "a.txt")
	locked := filepath.Join(dir, "b.txt")
	require.NoError(t, os.WriteFile(ok, []byte("a"), 0o600))
	require.NoError(t, os.WriteFile(locked, []byte("b"), 0o000))

	assert.ErrorIs(t, validatePaths([]string{ok, locked}), os.ErrPermission)
}

func TestValidatePathsRejectsDirectory(t *testing.T) {
	assert.ErrorContains(t, validatePaths([]string{t.TempDir()}), "is a directory")
}

func TestValidatePathsRejectsMissingFile(t *testing.T) {
	assert.Error(t, validatePaths([]string{filepath.Join(t.TempDir(), "nope")}))
}

func TestValidatePathsRejectsNonRegularFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no /dev/null on Windows")
	}
	assert.ErrorContains(t, validatePaths([]string{os.DevNull}), "not a regular file")
}

func TestValidatePathsAcceptsRegularFiles(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.txt")
	require.NoError(t, os.WriteFile(f, []byte("a"), 0o600))

	assert.NoError(t, validatePaths([]string{f}))
}
