package api

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-430: a redirect from https to http would send the API key unencrypted,
// even on the same host.
func TestRedirectFromHTTPSToHTTPDoesNotSendTheKey(t *testing.T) {
	calls := map[string]func(*Client) error{
		"read": func(c *Client) error {
			_, err := c.GetRoutine("r1")
			return err
		},
		"write": func(c *Client) error {
			_, err := c.CreateRoutineFolder(&CreateRoutineFolderRequest{})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"routine":{"id":"r1"},"routine_folder":{"id":7}}`))
			}))
			defer plain.Close()
			secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, plain.URL+r.URL.Path, http.StatusTemporaryRedirect)
			}))
			defer secure.Close()

			err := call(clientTrusting(secure, secure.URL))

			assert.Zero(t, requests.Load(), "unencrypted requests")
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "REDIRECTED", apiErr.ErrorCode)
		})
	}
}

// The usual redirect to the encrypted address of the same host is followed.
func TestReadRedirectedFromHTTPToHTTPSIsFollowed(t *testing.T) {
	var key string
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key = r.Header.Get("api-key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"routine":{"id":"r1","title":"Push Day"}}`))
	}))
	defer secure.Close()
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, secure.URL+r.URL.Path, http.StatusMovedPermanently)
	}))
	defer plain.Close()

	routine, err := clientTrusting(secure, plain.URL).GetRoutine("r1")

	require.NoError(t, err)
	assert.Equal(t, "Push Day", routine.Title)
	assert.Equal(t, "test-key", key)
}

// clientTrusting returns a client for baseURL that accepts server's certificate.
func clientTrusting(server *httptest.Server, baseURL string) *Client {
	c := NewClient("test-key", WithBaseURL(baseURL))
	c.httpClient.GetClient().Transport.(*readRetry).base = server.Client().Transport.(*http.Transport).Clone()
	return c
}
