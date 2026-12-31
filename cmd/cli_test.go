package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/stretchr/testify/require"
)

// This file is the seam for testing a whole command: fakeAPI is the Hevy API
// and cli runs hevycli against it.
//
//	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) { ... })
//	res := newCLI(t, server.URL).run("workout", "list", "-o", "json")

// cliArgsEnv carries the arguments, as a JSON array, when the test binary
// re-runs itself as hevycli. Execute ends in os.Exit and commands keep their
// flags in package variables, so each run needs its own process.
const cliArgsEnv = "HEVYCLI_TEST_CLI_ARGS"

// cliReadTOONEnv makes the re-run test binary read TOON files. hevycli itself does not
// know it: TestMain is not part of the program.
const cliReadTOONEnv = "HEVYCLI_TEST_READ_TOON"

// TestMain turns colour off, here and in the re-run binary: the tests compare
// plain text, and with CLICOLOR_FORCE set lipgloss would add escape sequences.
func TestMain(m *testing.M) {
	lipgloss.SetColorProfile(termenv.Ascii)
	if raw, ok := os.LookupEnv(cliArgsEnv); ok {
		var args []string
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			panic(err)
		}
		os.Args = append(os.Args[:1], args...)
		cmdutil.ReadTOON = os.Getenv(cliReadTOONEnv) != ""
		Execute()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// testAPIKey is the key newCLI writes to the default config file.
const testAPIKey = "default-file-key"

// cli is a hevycli installation in a throwaway home directory.
type cli struct {
	t     *testing.T
	home  string
	stdin string   // what the user types
	env   []string // extra environment variables, as NAME=value

	stdinFile *os.File // if set, standard input instead of stdin
}

type cliResult struct {
	exitCode int
	stdout   string
	stderr   string
}

// newCLI returns a cli whose default config file holds testAPIKey and baseURL.
func newCLI(t *testing.T, baseURL string) *cli {
	t.Helper()
	c := &cli{t: t, home: t.TempDir()}
	writeConfig(t, c.defaultConfig(), testAPIKey, baseURL)
	return c
}

func (c *cli) defaultConfig() string {
	return filepath.Join(c.home, ".hevycli", "config.yaml")
}

func writeConfig(t *testing.T, path, apiKey, baseURL string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	content := "api:\n  key: " + apiKey + "\n  base_url: " + baseURL + "\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

// run executes hevycli with args. The child gets none of the developer's
// HEVYCLI_* variables, and its HTTPS traffic goes to a proxy that refuses it,
// so a command that ignores the configured base URL fails with NETWORK_ERROR
// instead of reaching the real Hevy API.
func (c *cli) run(args ...string) cliResult {
	c.t.Helper()
	cmd, cleanUp := c.command(args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdin = strings.NewReader(c.stdin)
	if c.stdinFile != nil {
		cmd.Stdin = c.stdinFile
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		require.NoError(c.t, err)
	}
	cleanUp()
	return cliResult{
		exitCode: cmd.ProcessState.ExitCode(),
		stdout:   stdout.String(),
		stderr:   stderr.String(),
	}
}

// command returns hevycli with args, ready to start, as run describes it. The
// caller calls cleanUp once the process has ended.
func (c *cli) command(args ...string) (cmd *exec.Cmd, cleanUp func()) {
	c.t.Helper()

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "refused by the test proxy", http.StatusBadGateway)
	}))
	c.t.Cleanup(proxy.Close)

	rawArgs, err := json.Marshal(args)
	require.NoError(c.t, err)
	exe, err := os.Executable()
	require.NoError(c.t, err)

	cmd = exec.Command(exe)
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, "HEVYCLI_") && !strings.HasSuffix(strings.ToUpper(name), "_PROXY") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env,
		cliArgsEnv+"="+string(rawArgs),
		"HOME="+c.home,
		"USERPROFILE="+c.home, // os.UserHomeDir on Windows
		"HTTPS_PROXY="+proxy.URL,
		// The race detector pauses a race-built program for 1 s when it exits.
		// Keep the developer's own options; the last one given wins.
		"GORACE="+strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"),
	)
	collectCoverage := func() {}
	if testing.CoverMode() != "" {
		var dir string
		dir, collectCoverage = privateCoverDir(c.t)
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+dir)
	}
	cmd.Env = append(cmd.Env, c.env...)
	return cmd, collectCoverage
}

// privateCoverDir returns a coverage directory for one child process, and a
// function that moves its files to the directory go test reads.
//
// Children must not write to that one directly. On exit, each writes Go's
// coverage meta-data through a temporary file named after the time alone. The
// macOS clock ticks in microseconds, so two children can pick the same name;
// the second rename then fails, and Go prints "coverage meta-data emit failed"
// to the child's stderr.
func privateCoverDir(t *testing.T) (dir string, collect func()) {
	t.Helper()
	shared := os.Getenv("GOCOVERDIR")
	if shared == "" {
		return t.TempDir(), func() {}
	}
	// Inside shared, so that the files can be renamed into place.
	dir, err := os.MkdirTemp(shared, "cli-")
	require.NoError(t, err)
	return dir, func() {
		t.Helper()
		files, err := os.ReadDir(dir)
		require.NoError(t, err)
		for _, f := range files {
			require.NoError(t, os.Rename(filepath.Join(dir, f.Name()), filepath.Join(shared, f.Name())))
		}
		require.NoError(t, os.Remove(dir))
	}
}

// fakeAPI is an httptest Hevy API that records the API key of every request.
type fakeAPI struct {
	*httptest.Server
	mu   sync.Mutex
	keys []string
}

func newFakeAPI(t *testing.T, handler http.HandlerFunc) *fakeAPI {
	t.Helper()
	f := &fakeAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.keys = append(f.keys, r.Header.Get("api-key"))
		f.mu.Unlock()
		handler(w, r)
	}))
	t.Cleanup(f.Close)
	return f
}

// requestKeys returns the API key of every request received so far.
func (f *fakeAPI) requestKeys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.keys...)
}

// respond returns a handler that answers every request with status and body.
func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

// refusedURL is a base URL that refuses every connection. No server can listen on
// port 0: asking for it gives a free port instead. The port of a closed server is
// no substitute, because the next server can get it and answer (HEV-552).
const refusedURL = "http://127.0.0.1:0"
