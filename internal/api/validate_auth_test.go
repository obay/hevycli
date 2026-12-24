package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-166: a 200 reply that is not a workouts page does not prove that the API
// key works, so it is DECODE_ERROR. A wrong base URL or a proxy page is one.
func TestValidateAuth_NotAWorkoutsPageIsDecodeError(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
	}{
		{"HTML page", "text/html", `<html>maintenance</html>`},
		{"empty body", "application/json", ``},
		{"empty object", "application/json", `{}`},
		{"null", "application/json", `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			err := NewClient("k", WithBaseURL(srv.URL)).ValidateAuth()
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
		})
	}
}

// An account without workouts has a valid key.
func TestValidateAuth_EmptyAccountIsValid(t *testing.T) {
	srv := newJSONServer(t, map[string]string{"GET /workouts": `{"page":1,"page_count":0,"workouts":[]}`})

	require.NoError(t, NewClient("k", WithBaseURL(srv.URL)).ValidateAuth())
}
