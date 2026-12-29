//go:build unix

package config

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-115: only a regular file is made private. As root, a save to /dev/null
// would otherwise close it to every other program on the machine. A named pipe
// stands in for it here, because its owner may change its mode without root.
func TestSaveToKeepsModeOfSpecialFile(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "pipe")
	require.NoError(t, syscall.Mkfifo(pipe, 0o600))
	require.NoError(t, os.Chmod(pipe, 0o666)) // whatever the umask
	// Open for both, so that neither this nor the save waits for the other end.
	reader, err := os.OpenFile(pipe, os.O_RDWR, 0)
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()

	cfg := DefaultConfig()
	cfg.API.Key = "test-key"
	saveErr := SaveTo(cfg, pipe)

	info, err := os.Stat(pipe)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o666), info.Mode().Perm())

	require.NoError(t, saveErr)
	buf := make([]byte, 4096)
	n, err := reader.Read(buf)
	require.NoError(t, err)
	assert.Contains(t, string(buf[:n]), "key: test-key")
}

// HEV-115: saving to /dev/null succeeds and writes nothing.
func TestSaveToDevNull(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("as root, a regression would change the mode of the real /dev/null")
	}
	before, err := os.Stat(os.DevNull)
	require.NoError(t, err)

	require.NoError(t, SaveTo(DefaultConfig(), os.DevNull))

	after, err := os.Stat(os.DevNull)
	require.NoError(t, err)
	assert.Equal(t, before.Mode(), after.Mode())
}
