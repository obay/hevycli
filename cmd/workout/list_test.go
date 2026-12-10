package workout

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// TestListFetchModes checks that the fetch modes are mutually exclusive.
func TestListFetchModes(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "bare"},
		{name: "all", args: []string{"--all"}},
		{name: "page and limit", args: []string{"--page", "2", "--limit", "5"}},
		{name: "since and until", args: []string{"--since", "2024-01-01", "--until", "2024-02-01"}},
		{name: "all and page", args: []string{"--all", "--page", "2"}, wantErr: "[all page] were all set"},
		{name: "all and limit", args: []string{"--all", "--limit", "5"}, wantErr: "[all limit] were all set"},
		{name: "all and since", args: []string{"--all", "--since", "2024-01-01"}, wantErr: "[all since] were all set"},
		{name: "all and until", args: []string{"--all", "--until", "2024-01-01"}, wantErr: "[all until] were all set"},
		{name: "since and page", args: []string{"--since", "2024-01-01", "--page", "2"}, wantErr: "[page since] were all set"},
		{name: "since and limit", args: []string{"--since", "2024-01-01", "--limit", "2"}, wantErr: "[limit since] were all set"},
		{name: "until and page", args: []string{"--until", "2024-01-01", "--page", "2"}, wantErr: "[page until] were all set"},
		{name: "until and limit", args: []string{"--until", "2024-01-01", "--limit", "2"}, wantErr: "[limit until] were all set"},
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
		{name: "limit 11", opts: listOptions{page: 1, limit: 11}, wantErr: "invalid --limit 11: must be between 1 and 10"},
		{name: "limit 0", opts: listOptions{page: 1, limit: 0}, wantErr: "invalid --limit 0"},
		{name: "page 0", opts: listOptions{page: 0, limit: 10}, wantErr: "invalid --page 0: must be a positive integer"},
		{name: "all skips page checks", opts: listOptions{all: true}},
		{name: "valid dates", opts: listOptions{since: "2024-01-01", sinceSet: true, until: "2024-02-01", untilSet: true}},
		{name: "invalid since", opts: listOptions{since: "nope", sinceSet: true}, wantErr: `invalid --since "nope"`},
		{name: "invalid until", opts: listOptions{until: "2024-13-01", untilSet: true}, wantErr: `invalid --until "2024-13-01"`},
		{name: "empty since", opts: listOptions{sinceSet: true}, wantErr: `invalid --since ""`},
		{name: "empty until", opts: listOptions{untilSet: true}, wantErr: `invalid --until ""`},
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

// TestListEmptyDateFlags runs the real command to check that explicitly
// empty date flags are rejected before any request.
func TestListEmptyDateFlags(t *testing.T) {
	for _, flag := range []string{"--since=", "--until="} {
		t.Run(flag, func(t *testing.T) {
			cmd := &cobra.Command{
				Use:           "list",
				SilenceUsage:  true,
				SilenceErrors: true,
				RunE:          runList,
			}
			registerListFlags(cmd)
			cmd.SetArgs([]string{flag})
			err := cmd.Execute()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid --")
		})
	}
}

// workoutsClient serves pages of workouts, each given as RFC 3339 start
// times, and records the requested page numbers.
func workoutsClient(t *testing.T, pages [][]string, requested *[]int) *api.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		*requested = append(*requested, page)
		var items []map[string]any
		if page >= 1 && page <= len(pages) {
			for _, st := range pages[page-1] {
				items = append(items, map[string]any{"id": st, "start_time": st})
			}
		}
		body, _ := json.Marshal(map[string]any{"page": page, "page_count": len(pages), "workouts": items})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL))
}

func ids(ws []api.Workout) []string {
	out := make([]string, 0, len(ws))
	for _, w := range ws {
		out = append(out, w.ID)
	}
	return out
}

func TestFetchWorkouts(t *testing.T) {
	t.Run("since stops early", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-05T10:00:00Z", "2024-03-01T10:00:00Z"},
			{"2024-02-20T10:00:00Z", "2024-02-10T10:00:00Z"},
			{"2024-01-05T10:00:00Z"},
		}, &requested)
		got, err := fetchWorkouts(client, listOptions{since: "2024-03-01", sinceSet: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-05T10:00:00Z", "2024-03-01T10:00:00Z"}, ids(got))
		assert.Equal(t, []int{1, 2}, requested)
	})

	t.Run("out-of-order page comes out newest first", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-01T10:00:00Z", "2024-03-05T10:00:00Z", "2024-03-03T10:00:00Z"},
		}, &requested)
		got, err := fetchWorkouts(client, listOptions{since: "2024-01-01", sinceSet: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-05T10:00:00Z", "2024-03-03T10:00:00Z", "2024-03-01T10:00:00Z"}, ids(got))
	})

	t.Run("until covers the whole day", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-02T00:00:00Z", "2024-03-01T23:59:59Z", "2024-03-01T00:00:00Z"},
			{"2024-02-28T00:00:00Z"},
		}, &requested)
		got, err := fetchWorkouts(client, listOptions{until: "2024-03-01", untilSet: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-01T23:59:59Z", "2024-03-01T00:00:00Z", "2024-02-28T00:00:00Z"}, ids(got))
		assert.Equal(t, []int{1, 2}, requested)
	})

	t.Run("range with no workouts gives empty slice", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{{"2024-03-05T10:00:00Z"}}, &requested)
		got, err := fetchWorkouts(client, listOptions{
			since: "2023-01-01", sinceSet: true, until: "2023-01-31", untilSet: true,
		})
		require.NoError(t, err)
		assert.NotNil(t, got)
		out, err := json.Marshal(got)
		require.NoError(t, err)
		assert.Equal(t, "[]", string(out))
	})

	t.Run("all fetches every page", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{{"2024-03-05T10:00:00Z"}, {"2024-03-01T10:00:00Z"}}, &requested)
		got, err := fetchWorkouts(client, listOptions{all: true})
		require.NoError(t, err)
		assert.Len(t, got, 2)
	})

	t.Run("page mode requests one page", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{{"2024-03-05T10:00:00Z"}, {"2024-03-01T10:00:00Z"}}, &requested)
		got, err := fetchWorkouts(client, listOptions{page: 2, limit: 3})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-01T10:00:00Z"}, ids(got))
		assert.Equal(t, []int{2}, requested)
	})

	t.Run("empty feed gives empty slice", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, nil, &requested)
		got, err := fetchWorkouts(client, listOptions{page: 1, limit: 10})
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})
}

func TestFilterByDate(t *testing.T) {
	at := func(s string) api.Workout {
		ts, err := time.Parse(time.RFC3339, s)
		require.NoError(t, err)
		return api.Workout{ID: s, StartTime: ts}
	}
	ws := []api.Workout{at("2024-03-02T00:00:00Z"), at("2024-03-01T12:00:00Z"), at("2024-02-29T23:59:59Z")}
	r, err := listOptions{
		since: "2024-03-01", sinceSet: true, until: "2024-03-01", untilSet: true,
	}.dateRange()
	require.NoError(t, err)
	assert.Equal(t, []string{"2024-03-01T12:00:00Z"}, ids(filterByDate(ws, r)))
}
