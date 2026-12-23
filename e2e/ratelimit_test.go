package e2e

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Hevy's limit has lasted more than two minutes, so the suite must be patient
// for longer than that.
const longLimit = 4 * time.Minute

// limitedAPI answers 429 to every request until lifted returns true.
func limitedAPI(t *testing.T, lifted func() bool) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !lifted() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"workout_count": 3}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestRateLimit_RequestWaitsItOut(t *testing.T) {
	var waited time.Duration
	limit := newRateLimit(t, func(d time.Duration) { waited += d })
	url := limitedAPI(t, func() bool { return waited >= longLimit })

	got, err := apiClient{base: url, key: secretKey, limit: limit}.fetch("/workouts/count")
	if err != nil {
		t.Fatalf("after waiting %s: %v", waited, err)
	}
	if got["workout_count"] != 3.0 {
		t.Errorf("got %v, want the answer that came after the limit", got)
	}
}

// fakeCLI is a hevycli that exits with 4, the exit code of RATE_LIMITED, until
// the file it returns exists.
func fakeCLI(t *testing.T) (bin, lifted string) {
	t.Helper()
	dir := t.TempDir()
	bin, lifted = filepath.Join(dir, "hevycli"), filepath.Join(dir, "lifted")
	script := "#!/bin/sh\nif [ -e '" + lifted + "' ]; then echo done; exit 0; fi\necho partial\necho limited >&2\nexit 4\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, lifted
}

func TestRateLimit_CommandWaitsItOut(t *testing.T) {
	bin, lifted := fakeCLI(t)
	var waited time.Duration
	limit := newRateLimit(t, func(d time.Duration) {
		if waited += d; waited >= longLimit {
			if err := os.WriteFile(lifted, nil, 0o600); err != nil {
				t.Error(err)
			}
		}
	})

	res, err := Runner{Bin: bin, Limit: limit}.Run("workout", "count")
	if err != nil {
		t.Fatal(err)
	}
	if res != (Result{Stdout: "done\n"}) {
		t.Errorf("got %+v, want only what the last run left behind", res)
	}
}

// A run that stays rate limited says so once, and lists no check as failed
// because of it. The run is a child process, because it has to fail.
func TestRateLimit_InvalidRun(t *testing.T) {
	const asChild = "HEVYCLI_E2E_INVALID_RUN"
	if os.Getenv(asChild) != "" {
		invalidRun(t)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRateLimit_InvalidRun$", "-test.v")
	cmd.Env = append(os.Environ(), asChild+"=1")
	raw, err := cmd.CombinedOutput()
	out := string(raw)
	if err == nil {
		t.Error("the run passed, want it to fail")
	}
	for _, want := range []string{
		"--- FAIL: TestRateLimit_InvalidRun ",
		"--- FAIL: TestRateLimit_InvalidRun/real_failure ",
		"--- SKIP: TestRateLimit_InvalidRun/request ",
		"--- SKIP: TestRateLimit_InvalidRun/command ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in the output", want)
		}
	}
	if n := strings.Count(out, "RUN INVALID"); n != 1 {
		t.Errorf("the output says RUN INVALID %d times, want once", n)
	}
	if t.Failed() {
		t.Logf("output of the run:\n%s", out)
	}
}

// invalidRun is a small live suite under a limit that never ends.
func invalidRun(t *testing.T) {
	var waited time.Duration
	limit := newRateLimit(t, func(d time.Duration) {
		// The whole run shares one budget: it must not wait again per check.
		if waited += d; waited > 15*time.Minute {
			panic("the run waits without end")
		}
	})
	url := limitedAPI(t, func() bool { return false })
	bin, _ := fakeCLI(t)

	t.Run("real failure", func(t *testing.T) { t.Error("a field differs from the API") })
	t.Run("request", func(t *testing.T) {
		if _, err := (apiClient{base: url, key: secretKey, limit: limit}).fetch("/workouts/count"); err != nil {
			limit.giveUp(t, err)
		}
	})
	t.Run("command", func(t *testing.T) {
		if _, err := (Runner{Bin: bin, Limit: limit}).Run("workout", "count"); err != nil {
			limit.giveUp(t, err)
		}
		t.Error("a rate-limited command was taken for an answer")
	})
}
