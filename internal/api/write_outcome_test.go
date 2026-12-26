package api

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createRoutineDetails(t *testing.T, client *Client) string {
	t.Helper()
	_, err := client.CreateRoutine(&CreateRoutineRequest{})
	requireNetworkError(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	return apiErr.ErrorDetails
}

const mayBeSaved = "Hevy may have received the request, so the change may have been saved. Check with 'hevycli routine list --all' before you try again"

// A timeout looks the same from the outside whether the request was sent or not:
// http.Client replaces the error in both cases. Only a sent one may be saved.
func TestTimedOutWrite_MayBeSavedOnlyIfItWasSent(t *testing.T) {
	t.Parallel()

	t.Run("no answer over HTTP/1", func(t *testing.T) {
		t.Parallel()
		server, _ := hangingServer(t, 100, replyCount)
		client := NewClient("key", WithBaseURL(server.URL), WithTimeout(time.Second))
		assert.Equal(t, mayBeSaved, createRoutineDetails(t, client))
	})

	t.Run("no answer over HTTP/2", func(t *testing.T) {
		t.Parallel()
		server, _ := unstartedHangingServer(t, 100, replyCount)
		assert.Equal(t, mayBeSaved, createRoutineDetails(t, startHTTP2(server)))
	})

	t.Run("no connection", func(t *testing.T) {
		t.Parallel()
		client := NewClient("key", WithBaseURL("http://hevy.invalid"), WithTimeout(time.Second))
		client.httpClient.SetTransport(&http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			},
		})
		assert.Empty(t, createRoutineDetails(t, client))
	})
}

func TestWriteThatNeverConnected_IsNotSaidToBeSaved(t *testing.T) {
	t.Run("unknown host", func(t *testing.T) {
		client := NewClient("key", WithBaseURL("http://hevy.invalid"))
		client.httpClient.SetTransport(&http.Transport{
			DialContext: func(context.Context, string, string) (net.Conn, error) {
				return nil, &net.DNSError{Err: "no such host", Name: "hevy.invalid", IsNotFound: true}
			},
		})
		assert.Empty(t, createRoutineDetails(t, client))
	})

	// The TLS handshake comes before the request, so nothing was sent.
	t.Run("untrusted certificate", func(t *testing.T) {
		server := httptest.NewTLSServer(http.NotFoundHandler())
		defer server.Close()
		assert.Empty(t, createRoutineDetails(t, NewClient("key", WithBaseURL(server.URL))))
	})
}
