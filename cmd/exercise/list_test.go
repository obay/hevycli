package exercise

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// TestListFetchModes checks that --all cannot be combined with --page or
// --limit.
func TestListFetchModes(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "bare"},
		{name: "all", args: []string{"--all"}},
		{name: "page", args: []string{"--page", "2"}},
		{name: "limit", args: []string{"--limit", "50"}},
		{name: "page and limit", args: []string{"--page", "2", "--limit", "50"}},
		{name: "all and page", args: []string{"--all", "--page", "2"}, wantErr: "[all page] were all set"},
		{name: "all and limit", args: []string{"--all", "--limit", "5"}, wantErr: "[all limit] were all set"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{
				Use:           "list",
				SilenceUsage:  true,
				SilenceErrors: true,
				RunE:          func(*cobra.Command, []string) error { return nil },
			}
			registerListFlags(cmd)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestListOptionsValidate(t *testing.T) {
	tests := []struct {
		name    string
		opts    listOptions
		wantErr string
	}{
		{name: "defaults", opts: listOptions{page: 1, limit: 10}},
		{name: "limit 100", opts: listOptions{page: 1, limit: 100}},
		{name: "limit 101", opts: listOptions{page: 1, limit: 101}, wantErr: "invalid --limit 101: must be between 1 and 100"},
		{name: "limit 0", opts: listOptions{page: 1, limit: 0}, wantErr: "invalid --limit 0"},
		{name: "page 0", opts: listOptions{page: 0, limit: 10}, wantErr: "invalid --page 0: must be a positive integer"},
		{name: "all skips page checks", opts: listOptions{all: true, page: 1, limit: 10}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestFetchExercises(t *testing.T) {
	t.Run("all requests page size 100", func(t *testing.T) {
		var requested []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			requested = append(requested, r.URL.Query().Get("page")+"/"+r.URL.Query().Get("pageSize"))
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"page": %d, "page_count": 2, "exercise_templates": [{"id": "e%d", "title": "E%d"}]}`, page, page, page)
		}))
		defer srv.Close()

		client := api.NewClient("k", api.WithBaseURL(srv.URL))
		got, err := fetchExercises(client, listOptions{all: true})
		require.NoError(t, err)
		require.Len(t, got, 2)
		assert.Equal(t, "e2", got[1].ID)
		assert.Equal(t, []string{"1/100", "2/100"}, requested)
	})

	t.Run("page mode requests one page", func(t *testing.T) {
		var query string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"page": 2, "page_count": 5, "exercise_templates": [{"id": "e7", "title": "E"}]}`)
		}))
		defer srv.Close()

		client := api.NewClient("k", api.WithBaseURL(srv.URL))
		got, err := fetchExercises(client, listOptions{page: 2, limit: 50})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Contains(t, query, "page=2")
		assert.Contains(t, query, "pageSize=50")
	})

	t.Run("empty feed gives an empty slice", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"page": 1, "page_count": 0, "exercise_templates": []}`)
		}))
		defer srv.Close()

		client := api.NewClient("k", api.WithBaseURL(srv.URL))
		got, err := fetchExercises(client, listOptions{all: true})
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})
}

func TestUseInteractiveTable(t *testing.T) {
	tests := []struct {
		name        string
		interactive bool
		outputFmt   string
		modeFlagSet bool
		want        bool
	}{
		{name: "terminal, table output, no flags", interactive: true, outputFmt: "table", want: true},
		{name: "json output from config", interactive: true, outputFmt: "json", want: false},
		{name: "mode flag set", interactive: true, outputFmt: "table", modeFlagSet: true, want: false},
		{name: "not a terminal", interactive: false, outputFmt: "table", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, useInteractiveTable(tt.interactive, tt.outputFmt, tt.modeFlagSet))
		})
	}
}

func TestFetchExercisesErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	client := api.NewClient("k", api.WithBaseURL(srv.URL))

	for _, opts := range []listOptions{{all: true}, {page: 1, limit: 10}} {
		got, err := fetchExercises(client, opts)
		require.Error(t, err)
		assert.Nil(t, got)
	}
}

func TestTruncateString(t *testing.T) {
	assert.Equal(t, "short", truncateString("short", 30))
	assert.Equal(t, "ééééé...", truncateString("ééééééééééé", 8))
}
