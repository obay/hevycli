package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// executeArgsEnv carries the arguments for Execute when the test binary
// re-runs itself as the CLI. Execute ends in os.Exit, so the exit code can
// only be observed from outside the process.
const executeArgsEnv = "HEVYCLI_TEST_EXECUTE_ARGS"

func TestMain(m *testing.M) {
	if args, ok := os.LookupEnv(executeArgsEnv); ok {
		rootCmd.SetArgs(strings.Fields(args))
		Execute()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type cliResult struct {
	exitCode int
	stdout   string
	stderr   string
}

// runCLI runs Execute with args in a child process whose HTTPS traffic goes
// through a proxy that refuses every CONNECT. Every API call therefore fails
// with NETWORK_ERROR, deterministically and without reaching the Hevy API.
func runCLI(t *testing.T, args ...string) cliResult {
	t.Helper()
	return runCLIWithKey(t, "test-key-not-real", args...)
}

// runCLIWithKey is runCLI with the given API key; an empty key leaves the
// CLI unconfigured.
func runCLIWithKey(t *testing.T, apiKey string, args ...string) cliResult {
	t.Helper()

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "refused by test proxy", http.StatusBadGateway)
	}))
	t.Cleanup(proxy.Close)

	exe, err := os.Executable()
	require.NoError(t, err)

	cmd := exec.Command(exe)
	env := []string{}
	for _, kv := range os.Environ() {
		name := strings.SplitN(kv, "=", 2)[0]
		switch {
		case strings.HasPrefix(name, "HEVYCLI_"),
			strings.EqualFold(name, "HTTPS_PROXY"),
			strings.EqualFold(name, "HTTP_PROXY"),
			strings.EqualFold(name, "NO_PROXY"),
			name == "HOME":
			continue
		}
		env = append(env, kv)
	}
	cmd.Env = append(env,
		executeArgsEnv+"="+strings.Join(args, " "),
		"HOME="+t.TempDir(),
		"HEVYCLI_API_KEY="+apiKey,
		"HTTPS_PROXY="+proxy.URL,
		"NO_COLOR=1",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	code := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else {
		require.NoError(t, err)
	}
	return cliResult{exitCode: code, stdout: stdout.String(), stderr: stderr.String()}
}

// README "Error Codes": with --output json a failure carries its code, even
// though the command wraps the APIError in its own message.
func TestExecute_JSONErrorCarriesCodeOfWrappedAPIError(t *testing.T) {
	res := runCLI(t, "workout", "get", "some-workout-id", "-o", "json")

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), "stderr: %q", res.stderr)
	assert.Equal(t, "NETWORK_ERROR", body.Error.Code)
	assert.Contains(t, body.Error.Message, "failed to fetch workout")
}

// README "Exit Codes": a network error exits 5, whatever the output format.
func TestExecute_ExitsWithExitCodeOfWrappedAPIError(t *testing.T) {
	for _, format := range []string{"json", "table", "plain"} {
		t.Run(format, func(t *testing.T) {
			res := runCLI(t, "workout", "get", "some-workout-id", "-o", format)
			assert.Equal(t, 5, res.exitCode, "stderr: %q", res.stderr)
		})
	}
}

// README "Exit Codes": an error that is not an APIError stays a general error.
func TestExecute_ExitsOneForErrorWithoutAPIError(t *testing.T) {
	res := runCLIWithKey(t, "", "workout", "get", "some-workout-id", "-o", "json")
	assert.Equal(t, 1, res.exitCode, "stderr: %q", res.stderr)
}
