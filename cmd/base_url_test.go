package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// apiCommands holds arguments that make each command call the Hevy API, by
// command path. BODY stands for a JSON file that every write command accepts.
var apiCommands = map[string][]string{
	"config init":     {},
	"config set":      {"api-key", "typed-key"},
	"exercise create": {"--title", "Fly", "--muscle", "chest"},
	"exercise get":    {"ABC123"},
	"exercise list":   {},
	"exercise search": {"bench"},
	"folder create":   {"Push"},
	"folder get":      {"42"},
	"folder list":     {},
	"routine create":  {"--file", "BODY"},
	"routine get":     {"r1"},
	"routine list":    {},
	"routine update":  {"r1", "--file", "BODY"},
	"stats progress":  {"Bench Press"},
	"stats records":   {},
	"stats summary":   {},
	"workout count":   {},
	"workout create":  {"--file", "BODY"},
	"workout events":  {"--all"},
	"workout get":     {"w1"},
	"workout list":    {},
	"workout start":   {"--routine", "r1"},
	"workout update":  {"w1", "--file", "BODY"},
}

// otherCommands are the commands apiCommands leaves out, and why.
var otherCommands = map[string]string{
	"completion":           "does not call the API",
	"config show":          "does not call the API",
	"version":              "does not call the API",
	"exercise interactive": "needs a terminal before it calls the API",
	"routine builder":      "needs a terminal before it calls the API",
}

// leafCommands returns the path, without "hevycli", of every command that
// does something itself.
func leafCommands(parent *cobra.Command, prefix string) []string {
	var paths []string
	for _, c := range parent.Commands() {
		if c.HasSubCommands() {
			paths = append(paths, leafCommands(c, prefix+c.Name()+" ")...)
		} else if c.Name() != "help" {
			paths = append(paths, prefix+c.Name())
		}
	}
	return paths
}

// A new command must say here whether it calls the API, so it cannot skip
// the tests below unnoticed.
func TestEveryCommandIsCoveredByTheBaseURLTests(t *testing.T) {
	for _, path := range leafCommands(rootCmd, "") {
		_, calls := apiCommands[path]
		_, skipped := otherCommands[path]
		assert.True(t, calls != skipped, "%q must be in exactly one of apiCommands and otherCommands", path)
	}
}

// commandLine returns the full arguments of an apiCommands entry.
func commandLine(t *testing.T, path string) []string {
	t.Helper()
	body := filepath.Join(t.TempDir(), "body.json")
	require.NoError(t, os.WriteFile(body,
		[]byte(`{"workout":{"title":"T","is_private":true},"routine":{"title":"T"}}`), 0o600))

	args := strings.Fields(path)
	for _, arg := range apiCommands[path] {
		if arg == "BODY" {
			arg = body
		}
		args = append(args, arg)
	}
	return args
}

// HEV-27: every command that calls the API calls the configured api.base_url.
func TestCommandsUseConfiguredBaseURL(t *testing.T) {
	for path := range apiCommands {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusUnauthorized, `{"error":"no"}`))
			c := newCLI(t, server.URL)
			c.stdin = "y\ntyped-key\n" // config init: overwrite, then the key

			res := c.run(commandLine(t, path)...)

			assert.NotEmpty(t, server.requestKeys(), "no request reached the configured base URL; stderr: %s", res.stderr)
		})
	}
}

func TestBaseURLResponseReachesTheUser(t *testing.T) {
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/workouts/count" {
			t.Errorf("path = %q, want /v1/workouts/count", r.URL.Path)
		}
		respond(http.StatusOK, `{"workout_count":7}`)(w, r)
	})

	res := newCLI(t, server.URL+"/v1").run("workout", "count", "-o", "json")

	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
	assert.Contains(t, res.stdout, "7")
}

func TestBaseURLFromEnvironmentWins(t *testing.T) {
	fromFile := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":1}`))
	fromEnv := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":2}`))
	c := newCLI(t, fromFile.URL)
	c.env = []string{"HEVYCLI_API_BASE_URL=" + fromEnv.URL}

	c.run("workout", "count")

	assert.Empty(t, fromFile.requestKeys())
	assert.Equal(t, []string{testAPIKey}, fromEnv.requestKeys())
}

// HEV-365: request paths start with a slash, so a base URL that ends in one
// must not lead to /v1//workouts/count, which the Hevy API answers with 404.
// Today resty trims the slash; this test keeps that true.
func TestBaseURLMayEndInASlash(t *testing.T) {
	for source, setUp := range map[string]func(t *testing.T, address string) *cli{
		"config file": newCLI,
		"environment": func(t *testing.T, address string) *cli {
			c := newCLI(t, "https://file.example.invalid/v1")
			c.env = []string{"HEVYCLI_API_BASE_URL=" + address}
			return c
		},
		"config set": func(t *testing.T, address string) *cli {
			c := newCLI(t, "https://file.example.invalid/v1")
			res := c.run("config", "set", "base-url", address)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			return c
		},
	} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/workouts/count" {
					t.Errorf("path = %q, want /v1/workouts/count", r.URL.Path)
				}
				respond(http.StatusOK, `{"workout_count":7}`)(w, r)
			})

			res := setUp(t, server.URL+"/v1/").run("workout", "count", "-o", "json")

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "7")
		})
	}
}

// An empty base_url means the default API, not a request without a host.
func TestEmptyBaseURLMeansDefault(t *testing.T) {
	res := newCLI(t, `""`).run("config", "show")

	assert.Contains(t, res.stdout, "base_url: https://api.hevyapp.com/v1")
}
