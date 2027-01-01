package routine

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/config"
)

func TestFilterByFolder(t *testing.T) {
	one, two := 1, 2
	routines := []api.Routine{
		{ID: "a", FolderID: &one},
		{ID: "b", FolderID: &two},
		{ID: "c"},
	}
	tests := []struct {
		name string
		id   int
		want []string
	}{
		{"match", 1, []string{"a"}},
		{"no match", 9, nil},
		{"unfoldered never matches", 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, r := range filterByFolder(routines, tt.id) {
				got = append(got, r.ID)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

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
		{name: "folder", args: []string{"--folder", "3"}},
		{name: "all and page", args: []string{"--all", "--page", "2"}, wantErr: "[all page] were all set"},
		{name: "all and limit", args: []string{"--all", "--limit", "5"}, wantErr: "[all limit] were all set"},
		{name: "folder and page", args: []string{"--folder", "3", "--page", "2"}, wantErr: "[folder page] were all set"},
		{name: "folder and limit", args: []string{"--folder", "3", "--limit", "2"}, wantErr: "[folder limit] were all set"},
		{name: "folder and all", args: []string{"--folder", "3", "--all"}, wantErr: "[all folder] were all set"},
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
		{name: "all skips page checks", opts: listOptions{all: true, page: 1, limit: 10}},
		{name: "folder", opts: listOptions{folder: 5, folderSet: true}},
		{name: "folder 0", opts: listOptions{folder: 0, folderSet: true}, wantErr: "invalid folder ID 0"},
		{name: "folder negative", opts: listOptions{folder: -1, folderSet: true}, wantErr: "invalid folder ID -1"},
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

// routinesClient serves the given pages of routines, each routine being
// {id, folder_id}, and records the requested pageSize values.
func routinesClient(t *testing.T, pages [][][2]int, pageSizes *[]string) *api.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		*pageSizes = append(*pageSizes, r.URL.Query().Get("pageSize"))
		items := []map[string]any{}
		if page >= 1 && page <= len(pages) {
			for _, rt := range pages[page-1] {
				items = append(items, map[string]any{"id": fmt.Sprintf("r%d", rt[0]), "folder_id": rt[1]})
			}
		}
		body, _ := json.Marshal(map[string]any{"page": page, "page_count": len(pages), "routines": items})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL))
}

func TestFetchRoutines(t *testing.T) {
	pages := [][][2]int{{{1, 1}, {2, 2}}, {{3, 2}, {4, 1}}}

	t.Run("folder finds routine on page 2", func(t *testing.T) {
		var sizes []string
		client := routinesClient(t, pages, &sizes)
		got, _, err := fetchRoutines(client, listOptions{folder: 2, folderSet: true})
		require.NoError(t, err)
		require.Len(t, got, 2)
		assert.Equal(t, "r2", got[0].ID)
		assert.Equal(t, "r3", got[1].ID)
		assert.Equal(t, []string{"10", "10"}, sizes)
	})

	t.Run("no-match folder gives empty slice", func(t *testing.T) {
		var sizes []string
		client := routinesClient(t, pages, &sizes)
		got, _, err := fetchRoutines(client, listOptions{folder: 99, folderSet: true})
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Empty(t, got)
		out, err := json.Marshal(got)
		require.NoError(t, err)
		assert.Equal(t, "[]", string(out))
	})

	t.Run("all fetches every page", func(t *testing.T) {
		var sizes []string
		client := routinesClient(t, pages, &sizes)
		got, _, err := fetchRoutines(client, listOptions{all: true})
		require.NoError(t, err)
		assert.Len(t, got, 4)
	})

	t.Run("page mode requests one page", func(t *testing.T) {
		var sizes []string
		client := routinesClient(t, pages, &sizes)
		got, _, err := fetchRoutines(client, listOptions{page: 2, limit: 3})
		require.NoError(t, err)
		assert.Len(t, got, 2)
		assert.Equal(t, []string{"3"}, sizes)
	})

	t.Run("empty feed gives empty slice", func(t *testing.T) {
		var sizes []string
		client := routinesClient(t, nil, &sizes)
		got, _, err := fetchRoutines(client, listOptions{page: 1, limit: 10})
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})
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
		body := `{"page": ` + strconv.Itoa(page) + `, "page_count": 2, "routines": [{"id": "r", "folder_id": 1}]}`
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("k", api.WithBaseURL(srv.URL))
}

func TestFetchRoutinesErrors(t *testing.T) {
	tests := []struct {
		name     string
		failPage int
		opts     listOptions
	}{
		{name: "page mode", opts: listOptions{page: 1, limit: 10}},
		{name: "all", opts: listOptions{all: true}},
		{name: "folder fails on page 2", failPage: 2, opts: listOptions{folder: 1, folderSet: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := fetchRoutines(failingClient(t, tt.failPage), tt.opts)
			require.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestFetchRoutinesOutOfRangePage(t *testing.T) {
	var sizes []string
	client := routinesClient(t, [][][2]int{{{1, 1}}}, &sizes)
	got, _, err := fetchRoutines(client, listOptions{page: 5, limit: 10})
	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

// HEV-137, HEV-163: titles are cut by visible characters, so a cut never leaves half an
// accented letter or emoji, and only titles over 30 columns are cut.
func TestRoutineTableCutsLongTitlesByCharacter(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"accented, 31 characters", strings.Repeat("é", 31), strings.Repeat("é", 27) + "..."},
		{"emoji at the cut", strings.Repeat("a", 25) + "💪💪💪💪💪", strings.Repeat("a", 25) + "💪..."},
		{"flag at the cut", strings.Repeat("a", 26) + "🇨🇦🇨🇦🇨🇦", strings.Repeat("a", 26) + "..."},
		{"separate accents that fit", strings.Repeat("e\u0301", 30), strings.Repeat("e\u0301", 30)},
		{"double-width characters", strings.Repeat("腕", 30), strings.Repeat("腕", 13) + "..."},
		{"accented, 30 characters", strings.Repeat("é", 30), strings.Repeat("é", 30)},
		{"ASCII, 31 characters", strings.Repeat("a", 31), strings.Repeat("a", 27) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := routineTable([]api.Routine{{ID: "r1", Title: tt.title}}, &config.Config{}).Rows()
			require.Len(t, rows, 1)
			assert.Equal(t, tt.want, rows[0][1])
		})
	}
}
