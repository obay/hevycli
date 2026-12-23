package e2e

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// AGENTS.md promises that failures name fields and positions, never values.
const (
	secretName = "Zercher Squat"
	secretID   = "b459cba5-cd6d-463c-abd6-54f8eafcadcb"
	secretKey  = "11111111-2222-3333-4444-555555555555"
)

func checkFailure(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, secret := range []string{secretName, secretID, secretKey} {
		if strings.Contains(text, secret) {
			t.Errorf("failure text holds the value %q: %s", secret, text)
		}
	}
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("failure text does not say %q: %s", w, text)
		}
	}
}

func TestFailure_CommandNamesNoValues(t *testing.T) {
	for name, tc := range map[string]struct {
		args   []string
		stderr string
		want   []string
	}{
		"human output": {
			[]string{"stats", "progress", secretName},
			"Error: no data found for exercise '" + secretName + "'\n",
			[]string{"hevycli stats progress", "exit code 4"},
		},
		"JSON output": {
			[]string{"workout", "get", secretID, "-o", "json"},
			`{"error":{"code":"RATE_LIMITED","message":"workout ` + secretID + ` with key ` + secretKey + `"}}`,
			[]string{"hevycli workout get", "exit code 4", "RATE_LIMITED"},
		},
		"JSON output with a value as its code": {
			[]string{"workout", "get", secretID, "-o", "json"},
			`{"error":{"code":"` + secretName + `"}}`,
			[]string{"hevycli workout get", "exit code 4"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			checkFailure(t, failure(tc.args, Result{Stderr: tc.stderr, ExitCode: 4}), tc.want...)
		})
	}
}

func TestFetch_FailureNamesNoValues(t *testing.T) {
	answer := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
	}
	hangUp := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	item := "/workouts/" + secretID

	for name, tc := range map[string]struct {
		handler http.HandlerFunc
		path    string
		want    []string
	}{
		"error status":   {answer(500, secretName), item, []string{"GET /workouts/<id>", "500"}},
		"not JSON":       {answer(200, secretName), item, []string{"GET /workouts/<id>"}},
		"no answer":      {hangUp, item, []string{"GET /workouts/<id>", "EOF"}},
		"invalid path":   {answer(200, "{}"), item + "\n", []string{"GET /workouts/<id>"}},
		"list":           {answer(500, ""), "/workouts?page=2&pageSize=10", []string{"GET /workouts?page=2&pageSize=10:"}},
		"workout events": {answer(500, ""), "/workouts/events?since=2000-01-01T00:00:00Z", []string{"GET /workouts/events?since="}},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, err := apiClient{base: srv.URL, key: secretKey, limit: newRateLimit(t, time.Sleep)}.fetch(tc.path)
			if err == nil {
				t.Fatal("no error")
			}
			checkFailure(t, err.Error(), tc.want...)
		})
	}
}

// The guard's refusals end up in the same output.
func TestRun_RefusalNamesNoValues(t *testing.T) {
	for _, args := range [][]string{
		{"stats", "progress", "-" + secretName},
		{"workout", "export", secretID},
	} {
		_, err := Runner{Bin: "never-started"}.Run(args...)
		if err == nil {
			t.Fatalf("%q was not refused", args)
		}
		checkFailure(t, err.Error(), "refused", args[0]+" "+args[1])
	}
}
