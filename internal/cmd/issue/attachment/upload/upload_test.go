package upload

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunRejectsUnreadableFileBeforeUpload(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	dir := t.TempDir()
	ok := filepath.Join(dir, "a.txt")
	locked := filepath.Join(dir, "b.txt")
	require.NoError(t, os.WriteFile(ok, []byte("a"), 0o600))
	require.NoError(t, os.WriteFile(locked, []byte("b"), 0o000))

	cmd := &cobra.Command{}
	cmd.Flags().Bool("debug", false, "")

	err := run(cmd, []string{"TEST-1", ok, locked})

	// Fails in preflight, before any request is made.
	assert.ErrorIs(t, err, os.ErrPermission)
}
