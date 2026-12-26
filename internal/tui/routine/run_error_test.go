package routine

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

const (
	keyCtrlC = "\x03"
	// keyEsc is Ctrl+E, which escFilter turns into Esc: a real escape byte would
	// merge with the key sent right after it.
	keyEsc = "\x05"
)

func escFilter(_ tea.Model, msg tea.Msg) tea.Msg {
	if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyCtrlE {
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return msg
}

// HEV-98: without the exercises no routine can be built, so leaving then is not
// a cancel: Run must return the error, with the API error that sets the exit
// code.
func TestRunReturnsLoadErrorWhenUserLeaves(t *testing.T) {
	for name, leave := range map[string]string{
		"ctrl+c":                  keyCtrlC,
		"esc":                     keyEsc,
		"after visiting a screen": "Push\ra" + keyEsc + keyEsc + keyEsc,
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
			}))
			t.Cleanup(srv.Close)
			stdin, keys := io.Pipe()
			t.Cleanup(func() { _ = keys.Close() })
			terminal := &typist{keys: keys, wait: "failed to fetch exercises", then: leave}

			routine, err := Run(api.NewClient("k", api.WithBaseURL(srv.URL)),
				tea.WithInput(stdin), tea.WithOutput(terminal), tea.WithFilter(escFilter))

			assert.Nil(t, routine)
			require.ErrorIs(t, err, api.ErrInvalidAPIKey)
			assert.ErrorContains(t, err, "failed to fetch exercises")
		})
	}
}

// HEV-98: a routine that could not be saved is not a cancelled one. The failure
// stands until a later save works, also when its message has left the screen.
func TestRunReturnsSaveErrorUnlessRetryWorks(t *testing.T) {
	tests := []struct {
		name  string
		then  string // typed once the first save has failed
		saved bool
	}{
		{"leaves from the confirm screen", keyCtrlC, false},
		{"leaves after going back", keyEsc + keyEsc + keyEsc, false},
		{"tries again", "\r", true},
		{"goes back and tries again", keyEsc + "s\r", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method != http.MethodPost {
					fmt.Fprint(w, `{"page": 1, "page_count": 1, "exercise_templates": [{"id": "T1", "title": "Bench Press"}]}`)
					return
				}
				posts++
				if posts == 1 {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				fmt.Fprint(w, `{"routine": {"id": "R1", "title": "Push"}}`)
			}))
			t.Cleanup(srv.Close)
			stdin, keys := io.Pipe()
			t.Cleanup(func() { _ = keys.Close() })
			go func() { _, _ = io.WriteString(keys, "Push\ra") }()
			terminal := io.MultiWriter(
				&typist{keys: keys, wait: "Bench Press", then: "\rs\r"},
				&typist{keys: keys, wait: "failed to create routine", then: tt.then},
			)

			routine, err := Run(api.NewClient("k", api.WithBaseURL(srv.URL)),
				tea.WithInput(stdin), tea.WithOutput(terminal), tea.WithFilter(escFilter))

			if tt.saved {
				require.NoError(t, err)
				require.NotNil(t, routine)
				assert.Equal(t, "R1", routine.ID)
				return
			}
			assert.Nil(t, routine)
			require.ErrorIs(t, err, api.ErrInvalidAPIKey)
			assert.ErrorContains(t, err, "failed to create routine")
		})
	}
}
