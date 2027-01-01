package output

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A full disk can have room again a moment later. What is written then would follow a
// gap, and the command would report success for a result with a hole in it.
func TestNothingIsWrittenAfterAFailedWrite(t *testing.T) {
	stdout := os.Stdout
	t.Cleanup(func() { os.Stdout, Stdout.err = stdout, nil })
	readOnly, err := os.Open(os.DevNull)
	require.NoError(t, err)
	t.Cleanup(func() { _ = readOnly.Close() })
	path := filepath.Join(t.TempDir(), "result")
	file, err := os.Create(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })

	os.Stdout = file
	Println("first")
	require.NoError(t, WriteError())
	os.Stdout = readOnly
	Println("second")
	failed := WriteError()
	require.Error(t, failed)
	os.Stdout = file
	Println("third")
	Printf("%s\n", "fourth")
	_, err = Stdout.Write([]byte("fifth\n"))

	assert.Error(t, err)
	assert.Equal(t, failed, WriteError())
	text, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "first\n", string(text))
}
