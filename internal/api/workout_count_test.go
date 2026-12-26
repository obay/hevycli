package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-164: a 200 reply without a count is DECODE_ERROR, not a count of 0.
func TestGetWorkoutCount_NoCountIsDecodeError(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
	}{
		{"HTML page", "text/html", `<html>maintenance</html>`},
		{"empty body", "application/json", ``},
		{"empty object", "application/json", `{}`},
		{"null", "application/json", `null`},
		{"null count", "application/json", `{"workout_count":null}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			_, err := NewClient("k", WithBaseURL(srv.URL)).GetWorkoutCount()
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
			assert.NotContains(t, apiErr.Error(), "failed to", "the caller says what failed")
		})
	}
}

// An account without workouts has a real count of 0, which is not an error.
func TestGetWorkoutCount_ZeroIsACount(t *testing.T) {
	srv := newJSONServer(t, map[string]string{"GET /workouts/count": `{"workout_count":0}`})

	count, err := NewClient("k", WithBaseURL(srv.URL)).GetWorkoutCount()
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}
