package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-326: a base URL that no request can be sent to was reported as
// NETWORK_ERROR with exit code 5, which scripts retry. It is a mistake in the
// configuration, and the error names the variable or the file that holds it.

func TestInvalidBaseURLInEnvironmentStopsEveryAPICommand(t *testing.T) {
	for path := range apiCommands {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusOK, `{}`))
			c := newCLI(t, server.URL)
			c.env = []string{"HEVYCLI_API_BASE_URL=not-a-url"}
			c.stdin = "y\ntyped-key\n" // config init: overwrite, then the key
			before := readConfig(t, c)

			res := c.run(append(commandLine(t, path), "-o", "json")...)

			assertErrorCode(t, res, "GENERAL_ERROR")
			assert.Contains(t, res.stderr, `invalid base URL \"not-a-url\" in HEVYCLI_API_BASE_URL: must start with http:// or https://`)
			assert.Empty(t, res.stdout, "nothing is printed or asked before the error")
			assert.Empty(t, server.requestKeys())
			assert.Equal(t, before, readConfig(t, c))
		})
	}
}

func TestInvalidBaseURLInFileNamesTheFile(t *testing.T) {
	for _, value := range []string{"not-a-url", "ftp://example.com", "https://", "https://example.com:99999", "https://example.com/v1?a=b"} {
		t.Run(value, func(t *testing.T) {
			c := newCLI(t, "'"+value+"'")

			res := c.run("workout", "count")

			assert.Equal(t, 1, res.exitCode)
			assert.Contains(t, res.stderr, `invalid base URL "`+value+`" in `+c.defaultConfig()+": ")
			assert.NotContains(t, res.stderr, "NETWORK_ERROR")
		})
	}
}

// A mistake in the file that --config names is one in what the user passed;
// one in the default file or in the environment is not (see
// TestOtherFailuresHaveGeneralErrorCode).
func TestInvalidBaseURLErrorCodeAndSource(t *testing.T) {
	commands := []string{"workout count", "config set api-key new-key", "config init"}
	for _, args := range commands {
		for _, tt := range []struct {
			name     string
			flag     bool
			env      []string
			wantCode string
		}{
			{"default file", false, nil, "GENERAL_ERROR"},
			{"--config file", true, nil, "INVALID_INPUT"},
			{"environment over --config file", true, []string{"HEVYCLI_API_BASE_URL=bad"}, "GENERAL_ERROR"},
		} {
			t.Run(args+"/"+tt.name, func(t *testing.T) {
				c := newCLI(t, "not-a-url")
				c.env = tt.env
				c.stdin = "y\ntyped-key\n"
				line := append(strings.Fields(args), "-o", "json")
				if tt.flag {
					line = append(line, "--config", c.defaultConfig())
				}
				source := c.defaultConfig()
				if tt.env != nil {
					source = "HEVYCLI_API_BASE_URL"
				}

				res := c.run(line...)

				assertErrorCode(t, res, tt.wantCode)
				assert.Contains(t, res.stderr, " in "+source+": must start with")
			})
		}
	}
}

// Commands that send no request still work, so the value can be seen and
// corrected.
func TestInvalidBaseURLCanBeCorrected(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":7}`))
	c := newCLI(t, "not-a-url")

	show := c.run("config", "show")
	assert.Equal(t, 0, show.exitCode, "stderr: %s", show.stderr)
	assert.Contains(t, show.stdout, "base_url: not-a-url")

	unchecked := c.run("config", "set", "api-key", "new-key", "--validate=false")
	assert.Equal(t, 0, unchecked.exitCode, "stderr: %s", unchecked.stderr)

	set := c.run("config", "set", "base-url", server.URL)
	require.Equal(t, 0, set.exitCode, "stderr: %s", set.stderr)

	count := c.run("workout", "count")
	assert.Equal(t, 0, count.exitCode, "stderr: %s", count.stderr)
}

// A valid address in the environment is used whatever the file holds, and an
// empty one is ignored.
func TestInvalidBaseURLInFileIsNotUsedWhenTheEnvironmentHasOne(t *testing.T) {
	server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count":7}`))
	c := newCLI(t, "not-a-url")

	c.env = []string{"HEVYCLI_API_BASE_URL=" + server.URL}
	res := c.run("workout", "count")
	assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)

	c.env = []string{"HEVYCLI_API_BASE_URL="}
	res = c.run("workout", "count")
	assert.Contains(t, res.stderr, " in "+c.defaultConfig()+": ")
}
