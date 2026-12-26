package cmd

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// HEV-552: tests of a refused connection used the address of a closed server.
// Its port was free again, so another test server could take it and answer.
func TestRefusedURLStaysRefusedWhenAnotherServerAsksForItsAddress(t *testing.T) {
	url := refusedURL(t)

	listener, err := net.Listen("tcp", strings.TrimPrefix(url, "http://"))
	require.NoError(t, err)
	other := httptest.NewUnstartedServer(http.HandlerFunc(respond(http.StatusOK, `{"workout_count": 1}`)))
	_ = other.Listener.Close()
	other.Listener = listener
	other.Start()
	defer other.Close()

	res := newCLI(t, url).run("workout", "count", "-o", "json")

	assert.Equal(t, api.ExitNetworkError, res.exitCode, "stdout: %s", res.stdout)
	assert.Contains(t, res.stderr, "NETWORK_ERROR")
}
