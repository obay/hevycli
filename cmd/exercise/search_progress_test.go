package exercise

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What a person sees on the terminal while exercise search reads two pages.
func TestSearchProgressOnATerminal(t *testing.T) {
	const progress = "\rSearching... page 2" + eraseProgress
	tests := []struct {
		name       string
		args       []string
		failPage   string
		wantStderr string
	}{
		{name: "table", wantStderr: progress},
		{name: "json", args: []string{"-o", "json"}},
		{name: "quiet", args: []string{"--quiet"}},
		// The error is printed next, so it must start on a clean line.
		{name: "a page fails", failPage: "2", wantStderr: progress},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				page := r.URL.Query().Get("page")
				if page == tt.failPage {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"page":%s,"page_count":2,"exercise_templates":[{"id":"T%s","title":"Squat %s"}]}`, page, page, page)
			}))
			defer server.Close()

			config := filepath.Join(t.TempDir(), "config.yaml")
			require.NoError(t, os.WriteFile(config, []byte("api:\n  key: test\n  base_url: "+server.URL+"\n"), 0o600))

			realStderrIsTerminal := stderrIsTerminal
			stderrIsTerminal = func() bool { return true }
			defer func() { stderrIsTerminal = realStderrIsTerminal }()

			// The global flags of the root command that search reads.
			root := &cobra.Command{Use: "hevycli", SilenceErrors: true, SilenceUsage: true}
			root.PersistentFlags().String("config", "", "")
			root.PersistentFlags().StringP("output", "o", "", "")
			root.PersistentFlags().BoolP("quiet", "q", false, "")
			search := &cobra.Command{Use: "search", RunE: runSearch}
			root.AddCommand(search)
			var stderr bytes.Buffer
			root.SetErr(&stderr)
			root.SetArgs(append([]string{"search", "squat", "--config", config}, tt.args...))

			err := root.Execute()

			if tt.failPage == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			assert.Equal(t, tt.wantStderr, stderr.String())
		})
	}
}
