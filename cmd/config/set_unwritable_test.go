package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/tui/prompt"
)

// chmodForTest gives path the mode for this test only, so that the test's
// directory can be removed afterwards.
func chmodForTest(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not refuse writes by permission bits")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can write whatever the permission bits say")
	}
	info, err := os.Stat(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chmod(path, info.Mode().Perm()) })
	require.NoError(t, os.Chmod(path, mode))
}

// filesUnder lists everything below dir.
func filesUnder(t *testing.T, dir string) []string {
	t.Helper()
	var names []string
	require.NoError(t, filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		names = append(names, path)
		return err
	}))
	return names
}

// HEV-121: config set asked for the key and value, and only then said that it
// could not save them.
func TestInteractiveConfigSetWithUnwritableConfigFailsBeforePrompting(t *testing.T) {
	const before = "display:\n  units: metric\n"
	tests := []struct {
		name  string
		setup func(t *testing.T, home, path string)
	}{
		{"directory not writable, no file", func(t *testing.T, _, path string) {
			require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
			chmodForTest(t, filepath.Dir(path), 0o500)
		}},
		{"directory missing, parent not writable", func(t *testing.T, home, _ string) {
			chmodForTest(t, home, 0o500)
		}},
		{"file not writable", func(t *testing.T, _, path string) {
			require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
			require.NoError(t, os.WriteFile(path, []byte(before), 0o600))
			chmodForTest(t, path, 0o400)
		}},
	}
	for _, tt := range tests {
		for _, args := range [][]string{nil, {"date-format"}} {
			name := tt.name + ", asks for key and value"
			if args != nil {
				name = tt.name + ", asks for value"
			}
			t.Run(name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("HOME", home)
				path := filepath.Join(home, ".hevycli", "config.yaml")
				tt.setup(t, home, path)
				files := filesUnder(t, home)
				shown := answerPrompts(t, "2006-01-02", "date-format")

				err := setCmd.RunE(setCmd, args)

				assert.ErrorIs(t, err, fs.ErrPermission)
				assert.ErrorContains(t, err, "failed to save config: ")
				assert.ErrorContains(t, err, filepath.Dir(path))
				assert.Empty(t, *shown, "config set should not prompt before failing")
				assert.Equal(t, files, filesUnder(t, home))
			})
		}
	}
}

// A file that can be written is enough: its directory need not be writable.
func TestInteractiveConfigSetSavesAFileInAnUnwritableDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("display:\n  units: metric\n"), 0o600))
	chmodForTest(t, filepath.Dir(path), 0o500)
	answerPrompts(t, "", "units", "imperial")

	require.NoError(t, setCmd.RunE(setCmd, nil))

	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(saved), "units: imperial")
}

// A link to a file that does not exist yet is followed when saving, so the
// directory that matters is the one the link points to.
func TestInteractiveConfigSetSavesThroughALinkToAMissingFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	target := filepath.Join(t.TempDir(), "real.yaml")
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	chmodForTest(t, filepath.Dir(path), 0o500)
	answerPrompts(t, "", "units", "imperial")

	require.NoError(t, setCmd.RunE(setCmd, nil))

	saved, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Contains(t, string(saved), "units: imperial")
}

// Checking that the config can be saved must not leave anything behind, or
// change the file, when the user then cancels.
func TestCancelledInteractiveConfigSetLeavesNothingBehind(t *testing.T) {
	const before = "display:\n  units: metric\n"
	for _, existing := range []string{"nothing", "directory", "file"} {
		t.Run(existing, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			path := filepath.Join(home, ".hevycli", "config.yaml")
			if existing != "nothing" {
				require.NoError(t, os.Mkdir(filepath.Dir(path), 0o700))
			}
			if existing == "file" {
				require.NoError(t, os.WriteFile(path, []byte(before), 0o600))
			}
			files := filesUnder(t, home)
			cancelled := errors.New("cancelled")
			orig := selectPrompt
			t.Cleanup(func() { selectPrompt = orig })
			selectPrompt = func(string, []prompt.SelectOption, string) (*prompt.SelectOption, error) {
				// Nothing may be there while the prompt is open, either.
				assert.Equal(t, files, filesUnder(t, home))
				return nil, cancelled
			}

			err := setCmd.RunE(setCmd, nil)

			assert.ErrorIs(t, err, cancelled)
			assert.Equal(t, files, filesUnder(t, home))
			if existing == "file" {
				after, err := os.ReadFile(path)
				require.NoError(t, err)
				assert.Equal(t, before, string(after))
			}
		})
	}
}
