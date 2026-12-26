package routine

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

// HEV-286: the builder shows API errors on screen, so they have to say what
// failed, once: loading the exercises or saving the routine.
func TestBuilderAPIErrorSaysWhatFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	m, _ := newBuilder("Bench Press").Update(loadTemplates(client)())
	assert.Contains(t, m.View(), "Error: failed to fetch exercises: "+api.ErrInvalidAPIKey.Error())

	m, _ = newBuilder("Bench Press").Update(createRoutine(client, "Push", nil)())
	assert.Contains(t, m.View(), "Error: failed to create routine: "+api.ErrInvalidAPIKey.Error())
}
