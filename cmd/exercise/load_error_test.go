package exercise

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-286: the picker has no command around it that says what failed, so its
// own error does, once, and keeps the API error that sets the exit code.
func TestPickerLoadErrorSaysWhatFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := loadExerciseOptions(api.NewClient("k", api.WithBaseURL(srv.URL)))

	require.ErrorIs(t, err, api.ErrInvalidAPIKey)
	assert.EqualError(t, err, "failed to fetch exercises: "+api.ErrInvalidAPIKey.Error())
}
