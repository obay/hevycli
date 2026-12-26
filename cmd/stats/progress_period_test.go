package stats

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-285: without an exercise name, an unknown --period is found before the
// exercise picker opens and before any request. It used to load the exercise
// list and ask for an exercise first.
//
// The test calls runProgress itself, because the command accepts a missing name
// only when stdin is a terminal. The server rejects every request, so a picker
// that does open closes at once instead of waiting for a key.
func TestProgressChecksThePeriodBeforeThePicker(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	configFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(configFile, []byte("api:\n  key: k\n  base_url: "+srv.URL+"\n"), 0o600))
	cmd := &cobra.Command{}
	cmd.Flags().String("config", configFile, "")

	previous := progressPeriod
	t.Cleanup(func() { progressPeriod = previous })
	progressPeriod = "bogus"

	err := runProgress(cmd, nil)

	assert.EqualError(t, err, "invalid period: bogus (use week, month, year, or all)")
	assert.Zero(t, requests.Load(), "requests sent")
}
