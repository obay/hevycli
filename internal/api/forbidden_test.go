package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForbidden(t *testing.T) {
	tests := []struct {
		name string
		body string
		want *APIError
	}{
		{
			"code and message",
			`{"error":"routine-limit-exceeded","message":"Free accounts are limited to 4 routines."}`,
			&APIError{ErrorCode: "FORBIDDEN", ErrorMessage: "Free accounts are limited to 4 routines.", ErrorDetails: "routine-limit-exceeded", HTTPStatus: 403},
		},
		{
			"message only",
			`{"message":"Not yours"}`,
			&APIError{ErrorCode: "FORBIDDEN", ErrorMessage: "Not yours", HTTPStatus: 403},
		},
		// Without a message, the Hevy Pro hint is the best explanation there is.
		{"no body", "", ErrForbidden},
		{"no message", `{"error":"forbidden"}`, ErrForbidden},
		{"blank message", `{"error":"forbidden","message":"  "}`, ErrForbidden},
		{"not JSON", "<html>Forbidden</html>", ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, err := NewClient("k", WithBaseURL(server.URL)).CreateRoutine(&CreateRoutineRequest{})

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.want, apiErr)
		})
	}
}
