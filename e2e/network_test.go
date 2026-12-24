package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// flakyAPI drops the connection of the first failures requests, then answers.
// It returns its URL and the number of requests it got.
func flakyAPI(t *testing.T, failures int64) (string, *atomic.Int64) {
	t.Helper()
	var requests atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) <= failures {
			panic(http.ErrAbortHandler)
		}
		_, _ = w.Write([]byte(`{"workout_count": 3}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &requests
}

// flakyCLI is a hevycli whose first failures runs exit with 5, the exit code
// of NETWORK_ERROR. The returned function counts its runs.
func flakyCLI(t *testing.T, failures int) (bin string, runs func() int) {
	t.Helper()
	dir := t.TempDir()
	bin, log := filepath.Join(dir, "hevycli"), filepath.Join(dir, "runs")
	script := fmt.Sprintf("#!/bin/sh\necho run >>'%s'\nif [ $(wc -l <'%s') -gt %d ]; then echo done; exit 0; fi\n"+
		"echo partial\necho timeout >&2\nexit 5\n", log, log, failures)
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, func() int {
		raw, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(raw), "run\n")
	}
}

func noSleep(time.Duration) {}

func TestNetwork_RequestIsTriedAgain(t *testing.T) {
	url, _ := flakyAPI(t, 1)
	got, err := apiClient{base: url, key: secretKey, limit: newRateLimit(t, noSleep)}.fetch("/workouts/count")
	if err != nil {
		t.Fatalf("one network failure failed the request: %v", err)
	}
	if got["workout_count"] != 3.0 {
		t.Errorf("got %v, want the answer that came after the failure", got)
	}
}

func TestNetwork_CommandIsTriedAgain(t *testing.T) {
	bin, _ := flakyCLI(t, 1)
	res, err := Runner{Bin: bin, Limit: newRateLimit(t, noSleep)}.Run("workout", "count")
	if err != nil {
		t.Fatal(err)
	}
	if res != (Result{Stdout: "done\n"}) {
		t.Errorf("got %+v, want only what the second run left behind", res)
	}
}

func TestNetwork_RepeatedFailureStands(t *testing.T) {
	t.Run("request", func(t *testing.T) {
		url, requests := flakyAPI(t, 1000)
		_, err := apiClient{base: url, key: secretKey, limit: newRateLimit(t, noSleep)}.fetch("/workouts/count")
		if err == nil {
			t.Error("no error")
		}
		if n := requests.Load(); n != 2 {
			t.Errorf("the request was sent %d times, want 2", n)
		}
	})
	t.Run("command", func(t *testing.T) {
		bin, runs := flakyCLI(t, 1000)
		res, err := Runner{Bin: bin, Limit: newRateLimit(t, noSleep)}.Run("workout", "count")
		if err != nil {
			t.Fatal(err)
		}
		if res.ExitCode != 5 {
			t.Errorf("exit code %d, want 5", res.ExitCode)
		}
		if n := runs(); n != 2 {
			t.Errorf("the command ran %d times, want 2", n)
		}
	})
}

// A network that is down must not double the length of the whole run: each
// timeout takes 30 s, and the Makefile's -timeout would cut the run off.
func TestNetwork_RetriesPerRunAreLimited(t *testing.T) {
	const commands = 50
	bin, runs := flakyCLI(t, 1000)
	r := Runner{Bin: bin, Limit: newRateLimit(t, noSleep)}
	for range commands {
		if _, err := r.Run("workout", "count"); err != nil {
			t.Fatal(err)
		}
	}
	if extra := runs() - commands; extra < 2 || extra > 10 {
		t.Errorf("%d commands were tried again, want a few and at most 10", extra)
	}
}
