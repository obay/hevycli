package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-147: an --output value hevycli does not know was read as table, so a
// script that asked for "JSON" got a table and exit code 0.
func TestUnknownOutputFormatIsAnError(t *testing.T) {
	tests := []struct {
		args  string
		value string
	}{
		{"workout count -o xml", "xml"},
		{"workout count -o JSON", "JSON"},
		{"workout count --output=Table", "Table"},
		{"workout count --output=", ""},
		{"-o xml workout count", "xml"},
		{"config show -o xml", "xml"},
		{"config init -o xml", "xml"}, // skips the setup other commands run
		{"version -o xml", "xml"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))

			res := newCLI(t, server.URL).run(strings.Fields(tt.args)...)

			assert.Equal(t, 1, res.exitCode)
			assert.Empty(t, res.stdout)
			assert.Equal(t, `Error: invalid argument "`+tt.value+
				`" for "-o, --output" flag: must be json, table or plain`+"\n", res.stderr)
		})
	}
}

func TestKnownOutputFormats(t *testing.T) {
	for _, format := range []string{"json", "table", "plain"} {
		t.Run(format, func(t *testing.T) {
			server := newFakeAPI(t, respond(http.StatusOK, `{"workout_count": 42}`))

			res := newCLI(t, server.URL).run("workout", "count", "-o", format)

			assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			assert.Contains(t, res.stdout, "42")
			assert.Equal(t, format == "json", strings.HasPrefix(res.stdout, "{"), "stdout: %s", res.stdout)
		})
	}
}
