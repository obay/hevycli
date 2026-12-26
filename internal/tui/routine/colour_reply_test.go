//go:build darwin || linux

package routine

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/tui/ttytest"
)

// HEV-491: a late reply to the colour query is not typed text. It must not go into
// the routine's title, and its letters a and d must not add or delete an exercise.
func TestBuilderIgnoresLateColourReply(t *testing.T) {
	var saved struct {
		Routine struct {
			Title     string            `json:"title"`
			Exercises []json.RawMessage `json:"exercises"`
		} `json:"routine"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&saved))
			fmt.Fprint(w, `{"routine": {"id": "R1", "title": "Push"}}`)
			return
		}
		fmt.Fprint(w, `{"page": 1, "page_count": 1, "exercise_templates": [{"id": "T1", "title": "Bench Press"}]}`)
	}))
	t.Cleanup(srv.Close)

	var routine *api.Routine
	var err error
	ttytest.Run(t, func() { routine, err = Run(api.NewClient("k", api.WithBaseURL(srv.URL))) },
		ttytest.Step{Keys: ttytest.ColourReply + "Push\ra"},
		ttytest.Step{Wait: "Bench Press", Keys: "\r" + ttytest.ColourReply + "s\r"})

	require.NoError(t, err)
	require.NotNil(t, routine)
	assert.Equal(t, "Push", saved.Routine.Title)
	assert.Len(t, saved.Routine.Exercises, 1)
}
