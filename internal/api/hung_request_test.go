package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testTimeout stands in for DefaultTimeout. A read waits a third of it for a
// first answer.
const testTimeout = 3 * time.Second

// hangingServer gives no answer to its first `hangs` requests and lets reply
// answer the rest. It returns the server and the number of requests it got.
func hangingServer(t *testing.T, hangs int32, reply http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	server, requests := unstartedHangingServer(t, hangs, reply)
	server.Start()
	return server, requests
}

// unstartedHangingServer is hangingServer before it listens, for a test that
// picks the protocol.
func unstartedHangingServer(t *testing.T, hangs int32, reply http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	done := make(chan struct{})
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) <= hangs {
			_, _ = io.Copy(io.Discard, r.Body)
			select {
			case <-r.Context().Done():
			case <-done:
			}
			return
		}
		reply(w, r)
	}))
	t.Cleanup(func() {
		close(done)
		server.Close()
	})
	return server, &requests
}

// startHTTP2 starts server with HTTP/2, which the Hevy API speaks, and returns a
// client that trusts its certificate.
func startHTTP2(server *httptest.Server) *Client {
	server.EnableHTTP2 = true
	server.StartTLS()
	client := NewClient("key", WithBaseURL(server.URL), WithTimeout(testTimeout))
	client.httpClient.SetTransport(&readRetry{
		base: server.Client().Transport.(*http.Transport),
		wait: testTimeout / 3,
	})
	return client
}

func replyCount(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"workout_count": 7}`)
}

func requireNetworkError(t *testing.T, err error) {
	t.Helper()
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "NETWORK_ERROR", apiErr.ErrorCode)
}

func TestHungRead_IsSentAgain(t *testing.T) {
	t.Parallel()
	server, requests := hangingServer(t, 1, replyCount)

	count, err := NewClient("key", WithBaseURL(server.URL), WithTimeout(testTimeout)).GetWorkoutCount()

	require.NoError(t, err)
	assert.Equal(t, 7, count)
	assert.EqualValues(t, 2, requests.Load())
}

func TestHungRead_FailsWithinTheTimeoutWhenTheSecondHangsToo(t *testing.T) {
	t.Parallel()
	server, requests := hangingServer(t, 100, replyCount)

	start := time.Now()
	_, err := NewClient("key", WithBaseURL(server.URL), WithTimeout(testTimeout)).GetWorkoutCount()

	requireNetworkError(t, err)
	assert.EqualValues(t, 2, requests.Load(), "a read is sent at most twice")
	assert.Less(t, time.Since(start), 2*testTimeout, "the timeout covers both tries together")
}

func TestDroppedRead_IsSentAgain(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			panic(http.ErrAbortHandler) // closes the connection without an answer
		}
		replyCount(w, r)
	}))
	defer server.Close()

	count, err := NewClient("key", WithBaseURL(server.URL)).GetWorkoutCount()

	require.NoError(t, err)
	assert.Equal(t, 7, count)
}

// A write that got no answer may still have been carried out, so sending it
// again could create the workout twice.
//
// This needs HTTP/2. Over HTTP/1 a second try fails on the used-up body before it
// reaches the server, so the server would see one request even if writes were retried.
func TestHungWrite_IsNotSentAgain(t *testing.T) {
	t.Parallel()
	writes := map[string]func(*Client) error{
		"POST": func(c *Client) error { _, err := c.CreateWorkout(&CreateWorkoutRequest{}); return err },
		"PUT":  func(c *Client) error { _, err := c.UpdateWorkout("w1", &UpdateWorkoutRequest{}); return err },
	}
	for method, write := range writes {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			var protoMajor atomic.Int32
			server, requests := unstartedHangingServer(t, 100, replyCount)
			hang := server.Config.Handler
			server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				protoMajor.Store(int32(r.ProtoMajor))
				hang.ServeHTTP(w, r)
			})

			err := write(startHTTP2(server))

			requireNetworkError(t, err)
			assert.EqualValues(t, 1, requests.Load(), "a write is sent once")
			assert.EqualValues(t, 2, protoMajor.Load())
		})
	}
}

// An error status is an answer. Trying again at once would only prolong a rate limit.
func TestReadWithAnErrorStatus_IsNotSentAgain(t *testing.T) {
	server, requests := hangingServer(t, 0, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})

	_, err := NewClient("key", WithBaseURL(server.URL)).GetWorkoutCount()

	require.ErrorIs(t, err, ErrRateLimited)
	assert.EqualValues(t, 1, requests.Load())
}

// The short wait is for the start of an answer. A long one on a slow line is
// not cut off by it.
func TestSlowBody_IsReadToTheEnd(t *testing.T) {
	t.Parallel()
	server, requests := hangingServer(t, 0, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"workout_count":`)
		w.(http.Flusher).Flush()
		time.Sleep(testTimeout / 2)
		_, _ = io.WriteString(w, ` 7}`)
	})

	count, err := NewClient("key", WithBaseURL(server.URL), WithTimeout(testTimeout)).GetWorkoutCount()

	require.NoError(t, err)
	assert.Equal(t, 7, count)
	assert.EqualValues(t, 1, requests.Load())
}

// Over HTTP/2, which the Hevy API speaks, requests share one connection. If that
// connection is what hangs, trying again on it cannot help.
func TestHungRead_IsSentAgainOnANewConnection(t *testing.T) {
	t.Parallel()
	var hungConn atomic.Value
	done := make(chan struct{})
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, 2, r.ProtoMajor)
		hungConn.CompareAndSwap(nil, r.RemoteAddr)
		if hungConn.Load() == r.RemoteAddr {
			select {
			case <-r.Context().Done():
			case <-done:
			}
			return
		}
		replyCount(w, r)
	}))
	client := startHTTP2(server)
	defer server.Close()
	defer close(done)

	count, err := client.GetWorkoutCount()
	require.NoError(t, err)
	assert.Equal(t, 7, count)

	start := time.Now()
	_, err = client.GetWorkoutCount()
	require.NoError(t, err)
	assert.Less(t, time.Since(start), testTimeout/3, "the next read must not use the hung connection either")
}
