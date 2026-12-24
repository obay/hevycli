package cmd

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

const emptyConfigFlagErr = "--config is empty: give it the path of a config file"

// HEV-246: an empty --config, such as --config "$UNSET", was read as no
// --config at all, so the command ran on the account in the default file.
func TestEmptyConfigFlagIsAnError(t *testing.T) {
	lines := map[string][]string{
		"config show": {"config", "show"},
		"version":     {"version"},
	}
	for path := range apiCommands {
		lines[path] = commandLine(t, path)
	}
	for path, args := range lines {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			server := newFakeAPI(t, respond(http.StatusUnauthorized, `{}`))
			c := newCLI(t, server.URL)
			c.stdin = "y\ntyped-key\n" // config init: overwrite, then the key
			before := readFile(t, c.defaultConfig())

			res := c.run(append(args, "--config", "")...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, "Error: "+emptyConfigFlagErr+"\n", res.stderr)
			assert.Empty(t, server.requestKeys(), "a request was sent")
			assert.Equal(t, before, readFile(t, c.defaultConfig()), "the default file changed")
		})
	}
}

func TestEmptyConfigFlagSpellings(t *testing.T) {
	for name, args := range map[string][]string{
		"equals sign":        {"config", "show", "--config=", "-o", "json"},
		"before the command": {"--config", "", "config", "show", "-o", "json"},
	} {
		t.Run(name, func(t *testing.T) {
			res := newCLI(t, defaultURL).run(args...)
			assertJSONError(t, res, emptyConfigFlagErr)
			assertErrorCode(t, res, "INVALID_INPUT")
		})
	}
}
