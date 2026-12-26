package api

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

// readRetry sends a GET request a second time when the first one gets no
// answer: the connection fails, or no response headers arrive within wait.
// Single requests to the Hevy API sometimes hang like that while the ones
// around them are answered in well under a second.
//
// An error status is an answer and is not retried. Neither is any other method:
// a write that got no answer may still have been carried out.
//
// The second try, and every request after it, uses a new connection: over HTTP/2
// all requests share one, and it may be the connection that hangs.
//
// The client's own timeout covers both tries together.
type readRetry struct {
	wait time.Duration

	mu   sync.Mutex // guards base
	base *http.Transport
}

func (t *readRetry) transport() *http.Transport {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.base
}

// replace returns a transport that shares no connection with failed. Another
// request may have replaced failed already.
func (t *readRetry) replace(failed *http.Transport) *http.Transport {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.base == failed {
		t.base = failed.Clone()
		failed.CloseIdleConnections()
	}
	return t.base
}

// RoundTrip implements http.RoundTripper.
func (t *readRetry) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.transport()
	if req.Method != http.MethodGet {
		return base.RoundTrip(req)
	}

	ctx, cancel := context.WithCancel(req.Context())
	timer := time.AfterFunc(t.wait, cancel)
	resp, err := base.RoundTrip(req.Clone(ctx))
	inTime := timer.Stop()
	if err == nil && inTime {
		// ctx must outlive the body, which the caller has yet to read.
		resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}
		return resp, nil
	}
	cancel()
	if err == nil {
		// The headers arrived just as the wait ended, so the body is lost.
		_ = resp.Body.Close()
	} else if req.Context().Err() != nil {
		return nil, err // the client's timeout is used up
	}

	return t.replace(base).RoundTrip(req)
}

// cancelOnClose is a response body that releases its request's context.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelOnClose) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}
