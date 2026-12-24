package cmd

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The race detector pauses a race-built program for 1 s when it exits. The
// tests here start hevycli about a hundred times, so that pause is most of what
// `go test -race ./cmd` takes. Without -race there is no pause to find.
func TestCLIRunDoesNotWaitAtExit(t *testing.T) {
	c := newCLI(t, "http://127.0.0.1:0")

	// The fastest of a few runs, so a busy machine does not fail the test: the
	// pause slows down every run.
	fastest := time.Hour
	for range 5 {
		start := time.Now()
		res := c.run("version")
		elapsed := time.Since(start)
		require.Zero(t, res.exitCode, res.stderr)
		if elapsed < time.Second {
			return
		}
		fastest = min(fastest, elapsed)
	}
	t.Errorf("the fastest hevycli run took %s, want under 1s: it waits at exit", fastest)
}
