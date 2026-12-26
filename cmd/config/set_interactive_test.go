package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

// HEV-388: nothing can be saved in a pipe. The default file can be one too,
// here through a link to it.
func TestInteractiveConfigSetWithPipeFailsBeforePrompting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no /dev/fd")
	}
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer r.Close()
	_, err = w.WriteString("api:\n  key: pipe-key\n")
	require.NoError(t, err)
	require.NoError(t, w.Close())
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.Symlink(fmt.Sprintf("/dev/fd/%d", r.Fd()), path))
	shown := answerPrompts(t, "2006-01-02", "date-format")

	err = setCmd.RunE(setCmd, nil)

	assert.ErrorContains(t, err, path+" is a pipe")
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

// keysInHelp returns the keys that the help of config set lists, in order.
func keysInHelp(t *testing.T) []string {
	t.Helper()
	_, list, found := strings.Cut(setCmd.Long, "Available keys:\n")
	require.True(t, found, "the help has no list of keys")
	list, _, found = strings.Cut(list, "\n\n")
	require.True(t, found, "the list of keys in the help has no end")
	var keys []string
	for _, line := range strings.Split(list, "\n") {
		fields := strings.Fields(line)
		require.NotEmpty(t, fields)
		keys = append(keys, fields[0])
	}
	return keys
}

// HEV-123: the list of keys did not offer base-url, which the help lists.
func TestInteractiveConfigSetOffersEveryKeyInTheHelp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	answerPrompts(t, "")
	var offered []string
	cancelled := errors.New("cancelled")
	selectPrompt = func(_ string, options []prompt.SelectOption, _ string) (*prompt.SelectOption, error) {
		for _, o := range options {
			offered = append(offered, o.ID)
		}
		return nil, cancelled
	}

	require.ErrorIs(t, setCmd.RunE(setCmd, nil), cancelled)

	assert.Equal(t, keysInHelp(t), offered)
}

func TestInteractiveConfigSetSavesABaseURLPickedInTheList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shown := answerPrompts(t, "http://localhost:8080", "base-url")

	require.NoError(t, setCmd.RunE(setCmd, nil))

	assert.Equal(t, []string{"Select configuration key", "Enter base-url"}, *shown)
	saved, err := os.ReadFile(filepath.Join(home, ".hevycli", "config.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(saved), "base_url: http://localhost:8080\n")
}

// HEV-120: config set with only a key ignored the key and asked for it again.
func TestInteractiveConfigSetWithOnlyAKeyAsksForItsValue(t *testing.T) {
	tests := []struct {
		key    string
		choice string // picked in a list; empty when the value is typed
		typed  string
		prompt string
		saved  string
	}{
		{"units", "imperial", "", "Select measurement units", "units: imperial"},
		{"UNITS", "imperial", "", "Select measurement units", "units: imperial"},
		{"color", "false", "", "Enable colored output?", "color: false"},
		{"default-output", "json", "", "Select output format", "output_format: json"},
		{"output-format", "json", "", "Select output format", "output_format: json"},
		{"output", "json", "", "Select output format", "output_format: json"},
		{"date-format", "", "02/01/2006", "Enter date-format", "date_format: 02/01/2006"},
		{"time-format", "", "3PM", "Enter time-format", "time_format: 3PM"},
		{"base-url", "", "http://localhost:8080", "Enter base-url", "base_url: http://localhost:8080"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			var choices []string
			if tt.choice != "" {
				choices = []string{tt.choice}
			}
			shown := answerPrompts(t, tt.typed, choices...)

			require.NoError(t, setCmd.RunE(setCmd, []string{tt.key}))

			assert.Equal(t, []string{tt.prompt}, *shown)
			saved, err := os.ReadFile(filepath.Join(home, ".hevycli", "config.yaml"))
			require.NoError(t, err)
			assert.Contains(t, string(saved), tt.saved+"\n")
		})
	}
}

func TestInteractiveConfigSetWithOnlyAnAPIKeyNameAsksForTheAPIKey(t *testing.T) {
	for _, key := range []string{"api-key", "apikey", "key"} {
		t.Run(key, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			validate := validateKey
			t.Cleanup(func() { validateKey = validate })
			validateKey = false // no request to the Hevy API
			shown := answerPrompts(t, "typed-key")

			require.NoError(t, setCmd.RunE(setCmd, []string{key}))

			assert.Equal(t, []string{"Enter api-key"}, *shown)
			saved, err := os.ReadFile(filepath.Join(home, ".hevycli", "config.yaml"))
			require.NoError(t, err)
			assert.Contains(t, string(saved), "key: typed-key\n")
		})
	}
}

func TestInteractiveConfigSetWithOnlyAnUnknownKeyFailsBeforePrompting(t *testing.T) {
	for _, key := range []string{"bogus", ""} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			shown := answerPrompts(t, "x", "units", "imperial")

			err := setCmd.RunE(setCmd, []string{key})

			assert.ErrorContains(t, err, "unknown configuration key")
			assert.Empty(t, *shown, "config set should not prompt for an unknown key")
		})
	}
}

// HEV-400: Enter at the empty prompt saved an empty value over the existing one.
func TestInteractiveConfigSetWithAnEmptyAnswerChangesNothing(t *testing.T) {
	const before = "api:\n  key: saved-key\ndisplay:\n  date_format: 02/01/2006\n  time_format: 3PM\n"
	tests := []struct {
		name   string
		args   []string
		choice string // picked in the list of keys; empty when args name the key
		typed  string
		want   string
	}{
		{"api-key", []string{"api-key"}, "", "", "api-key"},
		{"apikey", []string{"apikey"}, "", "", "api-key"},
		{"key", []string{"key"}, "", "", "api-key"},
		{"api-key picked in the list", nil, "api-key", "", "api-key"},
		{"api-key with only spaces", []string{"api-key"}, "", "  ", "api-key"},
		{"date-format", []string{"date-format"}, "", "", "date-format"},
		{"date-format picked in the list", nil, "date-format", "", "date-format"},
		{"time-format", []string{"time-format"}, "", "", "time-format"},
		{"time-format picked in the list", nil, "time-format", "", "time-format"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			validate := validateKey
			t.Cleanup(func() { validateKey = validate })
			validateKey = false // no request to the Hevy API
			path := filepath.Join(home, ".hevycli", "config.yaml")
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
			require.NoError(t, os.WriteFile(path, []byte(before), 0o600))
			var choices []string
			if tt.choice != "" {
				choices = []string{tt.choice}
			}
			answerPrompts(t, tt.typed, choices...)

			err := setCmd.RunE(setCmd, tt.args)

			assert.ErrorContains(t, err, "no value entered for "+tt.want)
			var coded interface{ Code() string }
			if assert.ErrorAs(t, err, &coded) {
				assert.Equal(t, "INVALID_INPUT", coded.Code())
			}
			after, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, before, string(after), "the config file should not change")
		})
	}
}

// An empty base URL is an answer: it means the default address.
func TestInteractiveConfigSetWithAnEmptyBaseURLRestoresTheDefault(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("api:\n  base_url: http://localhost:8080\n"), 0o600))
	answerPrompts(t, "")

	require.NoError(t, setCmd.RunE(setCmd, []string{"base-url"}))

	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(saved), "localhost")
}

// An empty argument is not an empty answer: it is how to clear the saved key.
func TestConfigSetWithAnEmptyAPIKeyArgumentClearsTheKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".hevycli", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("api:\n  key: saved-key\n"), 0o600))
	shown := answerPrompts(t, "")

	require.NoError(t, setCmd.RunE(setCmd, []string{"api-key", ""}))

	assert.Empty(t, *shown)
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(saved), "saved-key")
}
