package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/tui/prompt"
)

// answerPrompts makes config set's prompts pick selections in order and type
// text, and returns the titles of the prompts that were shown.
func answerPrompts(t *testing.T, text string, selections ...string) *[]string {
	t.Helper()
	origSelect, origText := selectPrompt, textPrompt
	t.Cleanup(func() { selectPrompt, textPrompt = origSelect, origText })

	shown := &[]string{}
	selectPrompt = func(title string, options []prompt.SelectOption, _ string) (*prompt.SelectOption, error) {
		*shown = append(*shown, title)
		require.NotEmpty(t, selections, "unexpected prompt %q", title)
		id := selections[0]
		selections = selections[1:]
		for _, o := range options {
			if o.ID == id {
				return &o, nil
			}
		}
		require.Failf(t, "no such option", "%q in prompt %q", id, title)
		return nil, nil
	}
	textPrompt = func(title, _, _ string) (string, error) {
		*shown = append(*shown, title)
		return text, nil
	}
	return shown
}

// The tests below call setCmd.RunE directly: the argument check in front of
// it only lets a run without arguments through when stdin is a terminal.

func TestInteractiveConfigSetWithoutHomeFailsBeforePrompting(t *testing.T) {
	t.Setenv("HOME", "")
	t.Chdir(t.TempDir())
	shown := answerPrompts(t, "2006-01-02", "date-format")

	err := setCmd.RunE(setCmd, nil)

	assertOneClearError(t, err)
	assert.Empty(t, *shown, "config set should not prompt before failing")
}

func TestInteractiveConfigSetWithUnreadableConfigFailsBeforePrompting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("display: [broken\n"), 0o600))
	shown := answerPrompts(t, "2006-01-02", "date-format")

	err := setCmd.RunE(setCmd, nil)

	assert.ErrorContains(t, err, "failed to load config")
	assert.Empty(t, *shown, "config set should not prompt before failing")
}

func TestInteractiveConfigSetSavesTheAnswers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shown := answerPrompts(t, "", "units", "imperial")

	require.NoError(t, setCmd.RunE(setCmd, nil))

	assert.Len(t, *shown, 2)
	saved, err := os.ReadFile(filepath.Join(home, ".hevycli", "config.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(saved), "units: imperial")
}
