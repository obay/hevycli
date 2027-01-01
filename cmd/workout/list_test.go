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
		{name: "dates skip page checks", opts: listOptions{page: 0, limit: 0, dates: dr(t, "2024-01-01", "")}},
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
	// Never let a regression load the developer's real config or API key.
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HEVYCLI_API_KEY", "")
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
		items := []map[string]any{}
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
	withLocal(t, time.UTC) // fixtures use UTC calendar days
	t.Run("since stops early", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-05T10:00:00Z", "2024-03-01T10:00:00Z"},
			{"2024-02-20T10:00:00Z", "2024-02-10T10:00:00Z"},
			{"2024-01-05T10:00:00Z"},
		}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{dates: dr(t, "2024-03-01", "")})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-05T10:00:00Z", "2024-03-01T10:00:00Z"}, ids(got))
		assert.Equal(t, []int{1, 2}, requested)
	})

	t.Run("out-of-order page comes out newest first", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-01T10:00:00Z", "2024-03-05T10:00:00Z", "2024-03-03T10:00:00Z"},
		}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{dates: dr(t, "2024-01-01", "")})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-05T10:00:00Z", "2024-03-03T10:00:00Z", "2024-03-01T10:00:00Z"}, ids(got))
	})

	t.Run("until covers the whole day", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-02T00:00:00Z", "2024-03-01T23:59:59Z", "2024-03-01T00:00:00Z"},
			{"2024-02-28T00:00:00Z"},
		}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{dates: dr(t, "", "2024-03-01")})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-01T23:59:59Z", "2024-03-01T00:00:00Z", "2024-02-28T00:00:00Z"}, ids(got))
		assert.Equal(t, []int{1, 2}, requested)
	})

	t.Run("range with no workouts gives empty slice", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{{"2024-03-05T10:00:00Z"}}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{dates: dr(t, "2023-01-01", "2023-01-31")})
		require.NoError(t, err)
		assert.NotNil(t, got)
		out, err := json.Marshal(got)
		require.NoError(t, err)
		assert.Equal(t, "[]", string(out))
	})

	t.Run("all fetches every page", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{{"2024-03-05T10:00:00Z"}, {"2024-03-01T10:00:00Z"}}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{all: true})
		require.NoError(t, err)
		assert.Len(t, got, 2)
	})

	t.Run("page mode requests one page", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{{"2024-03-05T10:00:00Z"}, {"2024-03-01T10:00:00Z"}}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{page: 2, limit: 3})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-01T10:00:00Z"}, ids(got))
		assert.Equal(t, []int{2}, requested)
	})

	t.Run("empty feed gives empty slice", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, nil, &requested)
		got, _, err := fetchWorkouts(client, listOptions{page: 1, limit: 10})
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})
}

func TestFilterByDate(t *testing.T) {
	withLocal(t, time.UTC) // fixtures use UTC calendar days
	at := func(s string) api.Workout {
		ts, err := time.Parse(time.RFC3339, s)
		require.NoError(t, err)
		return api.Workout{ID: s, StartTime: ts}
	}
	ws := []api.Workout{at("2024-03-02T00:00:00Z"), at("2024-03-01T12:00:00Z"), at("2024-02-29T23:59:59Z")}
	r := dr(t, "2024-03-01", "2024-03-01")
	assert.Equal(t, []string{"2024-03-01T12:00:00Z"}, ids(filterByDate(ws, r)))

	// Workouts with an unknown start time are excluded, with --until alone too.
	undated := api.Workout{ID: "undated"}
	assert.Equal(t, []string{"2024-02-29T23:59:59Z"}, ids(filterByDate([]api.Workout{undated, ws[2]}, dr(t, "", "2024-03-01"))))
}

// failingClient serves a valid two-page feed but answers failPage with a
// 500. A failPage of 0 fails every page.
func failingClient(t *testing.T, failPage int) *api.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if failPage == 0 || page == failPage {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		body := `{"page": ` + strconv.Itoa(page) + `, "page_count": 2, "workouts": [{"id": "w", "start_time": "2024-03-05T10:00:00Z"}]}`
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL))
}

func TestFetchWorkoutsErrors(t *testing.T) {
	tests := []struct {
		name     string
		failPage int
		opts     listOptions
	}{
		{name: "page mode", opts: listOptions{page: 1, limit: 10}},
		{name: "all", opts: listOptions{all: true}},
		{name: "since fails on page 2", failPage: 2, opts: listOptions{dates: dr(t, "2024-01-01", "")}},
		{name: "until fails on page 2", failPage: 2, opts: listOptions{dates: dr(t, "", "2025-01-01")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := fetchWorkouts(failingClient(t, tt.failPage), tt.opts)
			require.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestFetchWorkoutsBoundariesAndPageSize(t *testing.T) {
	withLocal(t, time.UTC) // fixtures use UTC calendar days
	t.Run("since is inclusive and stops after the boundary page", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-05T10:00:00Z", "2024-03-01T00:00:00Z"},
			{"2024-02-29T23:59:59Z"},
			{"2024-02-01T10:00:00Z"},
		}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{dates: dr(t, "2024-03-01", "")})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-05T10:00:00Z", "2024-03-01T00:00:00Z"}, ids(got))
		assert.Equal(t, []int{1, 2}, requested)
	})

	t.Run("since and until together", func(t *testing.T) {
		var requested []int
		client := workoutsClient(t, [][]string{
			{"2024-03-10T10:00:00Z", "2024-03-05T10:00:00Z", "2024-03-01T00:00:00Z"},
			{"2024-02-28T10:00:00Z"},
		}, &requested)
		got, _, err := fetchWorkouts(client, listOptions{dates: dr(t, "2024-03-01", "2024-03-05")})
		require.NoError(t, err)
		assert.Equal(t, []string{"2024-03-05T10:00:00Z", "2024-03-01T00:00:00Z"}, ids(got))
	})

	t.Run("zero start time does not stop paging", func(t *testing.T) {
		stop := dateRange{since: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC), hasSince: true}.stopFunc()
		assert.False(t, stop([]api.Workout{{ID: "no-start"}}))
	})

	t.Run("request page sizes", func(t *testing.T) {
		var sizes []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sizes = append(sizes, r.URL.Query().Get("pageSize"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"page": 1, "page_count": 1, "workouts": []}`))
		}))
		defer srv.Close()
		client := api.NewClient("k", api.WithBaseURL(srv.URL))
		_, _, err := fetchWorkouts(client, listOptions{all: true})
		require.NoError(t, err)
		_, _, err = fetchWorkouts(client, listOptions{dates: dr(t, "2024-01-01", "")})
		require.NoError(t, err)
		_, _, err = fetchWorkouts(client, listOptions{page: 1, limit: 3})
		require.NoError(t, err)
		assert.Equal(t, []string{"10", "10", "3"}, sizes)
	})
}

// dr parses date flags for tests. An empty string means the flag is not set.
func dr(t *testing.T, since, until string) dateRange {
	t.Helper()
	r, err := parseDateRange(since, since != "", until, until != "")
	require.NoError(t, err)
	return r
}

func TestParseDateRange(t *testing.T) {
	tests := []struct {
		name               string
		since, until       string
		sinceSet, untilSet bool
		wantErr            string
	}{
		{name: "none"},
		{name: "valid", since: "2024-01-01", sinceSet: true, until: "2024-02-01", untilSet: true},
		{name: "same day", since: "2024-03-01", sinceSet: true, until: "2024-03-01", untilSet: true},
		{name: "invalid since", since: "nope", sinceSet: true, wantErr: `invalid --since "nope"`},
		{name: "invalid until", until: "2024-13-01", untilSet: true, wantErr: `invalid --until "2024-13-01"`},
		{name: "year one since", since: "0001-01-01", sinceSet: true},
		{name: "year zero until", until: "0000-12-31", untilSet: true},
		{name: "empty since", sinceSet: true, wantErr: `invalid --since ""`},
		{name: "empty until", untilSet: true, wantErr: `invalid --until ""`},
		{name: "since after until", since: "2024-03-02", sinceSet: true, until: "2024-03-01", untilSet: true, wantErr: "after --until"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseDateRange(tt.since, tt.sinceSet, tt.until, tt.untilSet)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestParseDateRangeSentinels(t *testing.T) {
	r, err := parseDateRange("0001-01-01", true, "", false)
	require.NoError(t, err)
	assert.True(t, r.hasSince)
	assert.False(t, r.isZero(), "since 0001-01-01 is a bound")

	r, err = parseDateRange("", false, "0000-12-31", true)
	require.NoError(t, err)
	assert.True(t, r.hasUntil)
	assert.False(t, r.isZero(), "until 0000-12-31 is a bound")
}

func TestFetchAllWorkoutsDropsDuplicatesAcrossPages(t *testing.T) {
	// A workout inserted mid-fetch shifted "b" from page 1 onto page 2.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		bodies := map[int]string{
			1: `{"page": 1, "page_count": 2, "workouts": [{"id": "a"}, {"id": "b"}]}`,
			2: `{"page": 2, "page_count": 2, "workouts": [{"id": "b"}, {"id": "c"}]}`,
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(bodies[page]))
	}))
	defer srv.Close()

	got, err := fetchAllWorkouts(api.NewClient("k", api.WithBaseURL(srv.URL)), nil)
	require.NoError(t, err)
	var ids []string
	for _, w := range got {
		ids = append(ids, w.ID)
	}
	assert.Equal(t, []string{"a", "b", "c"}, ids)
}

// A workout saved in the app while the list is fetched can start a new page.
// The list is fetched again instead of failing.
func TestFetchWorkoutsPageCountChanges(t *testing.T) {
	withLocal(t, time.UTC) // fixtures use UTC calendar days
	for name, opts := range map[string]listOptions{
		"all":   {all: true},
		"since": {dates: dr(t, "2024-01-01", "")},
		"until": {dates: dr(t, "", "2024-12-31")},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				pages := []string{"2024-03-03T10:00:00Z", "2024-03-02T10:00:00Z", "2024-03-01T10:00:00Z"}
				if requests == 1 { // before the newest workout was saved
					pages = pages[1:]
				}
				page, _ := strconv.Atoi(r.URL.Query().Get("page"))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"page": ` + strconv.Itoa(page) + `, "page_count": ` + strconv.Itoa(len(pages)) +
					`, "workouts": [{"id": "` + pages[page-1] + `", "start_time": "` + pages[page-1] + `"}]}`))
			}))
			defer srv.Close()

			got, _, err := fetchWorkouts(api.NewClient("k", api.WithBaseURL(srv.URL)), opts)
			require.NoError(t, err)
			assert.Equal(t, []string{"2024-03-03T10:00:00Z", "2024-03-02T10:00:00Z", "2024-03-01T10:00:00Z"}, ids(got))
		})
	}
}
