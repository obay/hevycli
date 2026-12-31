package cmd

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fileWrites are all commands that take a file, each with a whole file for it.
var fileWrites = []struct {
	args    []string
	content string
}{
	{[]string{"routine", "create"}, `{"routine":` + fileRecords[0].fields + `}`},
	{[]string{"routine", "update", "x1"}, `{"routine":` + fileRecords[0].fields + `}`},
	{[]string{"workout", "create"}, `{"workout":` + fileRecords[1].fields + `}`},
	{[]string{"workout", "update", "x1"}, `{"workout":` + fileRecords[1].fields + `}`},
	{[]string{"exercise", "create"}, `{"exercise":` + fileExercise + `}`},
}

// runWithStdin runs a command that writes, with stdin as its standard input. It returns
// the result and the bodies that the fake server received.
func runWithStdin(t *testing.T, stdin string, args ...string) (cliResult, []string) {
	t.Helper()
	var sent []string // the CLI has ended before this is read
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent = append(sent, string(body))
		reply := `{"` + args[0] + `":{"id":"x1","title":"Old"}}`
		if args[0] == "exercise" {
			reply = `{"id":123}`
		}
		respond(http.StatusOK, reply)(w, r)
	})
	c := newCLI(t, server.URL)
	c.stdin = stdin
	res := c.run(args...)
	return res, sent
}

// E12 in docs/plan.md: --file - reads standard input, so that an agent needs no temporary
// file. What is sent is the same as from a file.
func TestFileDashReadsStdin(t *testing.T) {
	for _, write := range fileWrites {
		t.Run(strings.Join(write.args, " "), func(t *testing.T) {
			res, fromFile := runWithStdin(t, "", append(write.args, "--file", inputFile(t, write.content))...)
			require.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
			require.Len(t, fromFile, 1)

			for _, flag := range [][]string{{"--file", "-"}, {"--file=-"}, {"-f", "-"}, {"-f-"}} {
				res, fromStdin := runWithStdin(t, write.content, append(write.args, flag...)...)

				assert.Equal(t, 0, res.exitCode, "%s, stderr: %s", flag, res.stderr)
				assert.Equal(t, fromFile, fromStdin, "%s", flag)
			}
		})
	}
}

// Nothing on standard input is what a failed command before a pipe leaves.
func TestFileDashStopsOnEmptyStdin(t *testing.T) {
	for _, write := range fileWrites {
		t.Run(strings.Join(write.args, " "), func(t *testing.T) {
			res, sent := runWithStdin(t, "", append(write.args, "--file", "-", "--title", "New", "-o", "json")...)

			assert.Contains(t, refusedMessage(t, res, sent), "the file is empty; nothing was sent")
		})
	}
}

// An empty --file, such as from --file "$UNSET", names no file. The error says so, not only
// that a file without a name does not exist.
func TestEmptyFileFlagIsNamed(t *testing.T) {
	for _, write := range fileWrites {
		t.Run(strings.Join(write.args, " "), func(t *testing.T) {
			res, sent := runWithStdin(t, write.content, append(write.args, "--file", "", "--title", "New", "-o", "json")...)

			assert.Contains(t, refusedMessage(t, res, sent), "--file is empty")
		})
	}
}

// The help of every command that takes a file says how to give it on standard input.
func TestHelpNamesStdin(t *testing.T) {
	for _, write := range fileWrites {
		t.Run(strings.Join(write.args, " "), func(t *testing.T) {
			help := newCLI(t, defaultURL).run(write.args[0], write.args[1], "--help")

			require.Zero(t, help.exitCode, help.stderr)
			assert.Regexp(t, `--file string +JSON file .*, or - for standard input`, help.stdout)
			assert.Contains(t, help.stdout, "--file - <", "an example")
		})
	}
}
