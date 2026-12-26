package config

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runInitWithAnswers runs config init with answers typed on stdin, against an
// API that accepts any key. It returns what was printed to stdout, how many
// requests the API got, and the error.
func runInitWithAnswers(t *testing.T, answers string) (string, int, error) {
	t.Helper()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"page":1,"page_count":1,"workouts":[]}`)
	}))
	defer server.Close()
	t.Setenv("HEVYCLI_API_BASE_URL", server.URL)

	dir := t.TempDir()
	inPath, outPath := filepath.Join(dir, "stdin"), filepath.Join(dir, "stdout")
	require.NoError(t, os.WriteFile(inPath, []byte(answers), 0o600))
	in, err := os.Open(inPath)
	require.NoError(t, err)
	defer func() { _ = in.Close() }()
	out, err := os.Create(outPath)
	require.NoError(t, err)
	defer func() { _ = out.Close() }()

	stdin, stdout := os.Stdin, os.Stdout
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()
	os.Stdin, os.Stdout = in, out
	runErr := initCmd.RunE(initCmd, nil)

	printed, err := os.ReadFile(outPath)
	require.NoError(t, err)
	return string(printed), requests, runErr
}

// HEV-442: config init asked for the API key, units and output format, and only
// then said that it could not save them.
func TestConfigInitWithUnwritableConfigFailsBeforeAsking(t *testing.T) {
	const before = "display:\n  units: metric\n"
	tests := []struct {
		name    string
		answers string
		setup   func(t *testing.T, home, path string)
	}{
		{"directory not writable, no file", "typed-key\nimperial\njson\n", func(t *testing.T, _, path string) {
			require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
			chmodForTest(t, filepath.Dir(path), 0o500)
		}},
		{"directory missing, parent not writable", "typed-key\nimperial\njson\n", func(t *testing.T, home, _ string) {
			chmodForTest(t, home, 0o500)
		}},
		{"file not writable", "y\ntyped-key\nimperial\njson\n", func(t *testing.T, _, path string) {
			require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
			require.NoError(t, os.WriteFile(path, []byte(before), 0o600))
			chmodForTest(t, path, 0o400)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			path := filepath.Join(home, ".hevycli", "config.yaml")
			tt.setup(t, home, path)
			files := filesUnder(t, home)

			printed, requests, err := runInitWithAnswers(t, tt.answers)

			assert.ErrorIs(t, err, fs.ErrPermission)
			assert.ErrorContains(t, err, "failed to save config: ")
			assert.ErrorContains(t, err, filepath.Dir(path))
			assert.Empty(t, printed, "config init should print nothing before failing")
			assert.Zero(t, requests, "config init should not check a key it cannot save")
			assert.Equal(t, files, filesUnder(t, home))
		})
	}
}

// A file that can be written is enough: its directory need not be writable.
func TestConfigInitSavesAFileInAnUnwritableDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("display:\n  units: metric\n"), 0o600))
	chmodForTest(t, filepath.Dir(path), 0o500)

	_, _, err := runInitWithAnswers(t, "y\ntyped-key\nimperial\njson\n")

	require.NoError(t, err)
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(saved), "key: typed-key")
	assert.Contains(t, string(saved), "units: imperial")
}
