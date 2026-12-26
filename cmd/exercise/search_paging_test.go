package exercise

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// searchReply is one raw answer of GET /exercise_templates.
type searchReply struct {
	page, pageCount int
	ids             []string
}

// searchPages runs "exercise search squat -o json" against a server that gives
// replies in order, whatever page is asked for. It returns the IDs printed,
// the pages requested, and the error.
func searchPages(t *testing.T, limit int, replies []searchReply) (ids, requested []string, err error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.Query().Get("page"))
		if len(requested) > len(replies) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		reply := replies[len(requested)-1]
		templates := []map[string]string{}
		for _, id := range reply.ids {
			templates = append(templates, map[string]string{"id": id, "title": "Squat " + id})
		}
		list, _ := json.Marshal(templates)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"page":%d,"page_count":%d,"exercise_templates":%s}`, reply.page, reply.pageCount, list)
	}))
	defer server.Close()

	config := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(config, []byte("api:\n  key: test\n  base_url: "+server.URL+"\n"), 0o600))

	root := &cobra.Command{Use: "hevycli", SilenceErrors: true, SilenceUsage: true}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().StringP("output", "o", "", "")
	root.PersistentFlags().BoolP("quiet", "q", false, "")
	search := &cobra.Command{Use: "search", RunE: runSearch}
	realLimit := searchLimit
	defer func() { searchLimit = realLimit }()
	search.Flags().IntVar(&searchLimit, "limit", 20, "")
	root.AddCommand(search)
	root.SetArgs([]string{"search", "squat", "--config", config, "-o", "json", "--limit", strconv.Itoa(limit)})

	stdout, createErr := os.Create(filepath.Join(t.TempDir(), "stdout"))
	require.NoError(t, createErr)
	defer func() { _ = stdout.Close() }()
	realStdout := os.Stdout
	os.Stdout = stdout
	defer func() { os.Stdout = realStdout }()

	if err = root.Execute(); err != nil {
		return nil, requested, err
	}

	_, seekErr := stdout.Seek(0, io.SeekStart)
	require.NoError(t, seekErr)
	var got struct {
		Count     int `json:"count"`
		Templates []struct {
			ID string `json:"id"`
		} `json:"exercise_templates"`
	}
	require.NoError(t, json.NewDecoder(stdout).Decode(&got))
	for _, tmpl := range got.Templates {
		ids = append(ids, tmpl.ID)
	}
	assert.Equal(t, len(ids), got.Count)
	return ids, requested, nil
}

// A template added between two requests moves the last match of page 1 onto
// page 2, so the API sends it twice.
func TestSearchListsATemplateOnceWhenOneIsAddedDuringTheFetch(t *testing.T) {
	ids, _, err := searchPages(t, 20, []searchReply{
		{page: 1, pageCount: 2, ids: []string{"A", "B"}},
		{page: 2, pageCount: 2, ids: []string{"B", "C"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"A", "B", "C"}, ids)
}

func TestSearchRepeatedTemplateDoesNotUseUpTheLimit(t *testing.T) {
	ids, _, err := searchPages(t, 3, []searchReply{
		{page: 1, pageCount: 2, ids: []string{"A", "B"}},
		{page: 2, pageCount: 2, ids: []string{"B", "C", "D"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"A", "B", "C"}, ids)
}

func TestSearchStopsFetchingAtTheLimit(t *testing.T) {
	ids, requested, err := searchPages(t, 2, []searchReply{
		{page: 1, pageCount: 3, ids: []string{"A", "B", "C"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"A", "B"}, ids)
	assert.Equal(t, []string{"1"}, requested)
}

func TestSearchFailsWhenTheAPIReturnsAnotherPage(t *testing.T) {
	_, _, err := searchPages(t, 20, []searchReply{
		{page: 1, pageCount: 2, ids: []string{"A"}},
		{page: 1, pageCount: 2, ids: []string{"A"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requested page 2 but the API returned page 1")
}

// The added template can also start a new page. The search then starts again,
// like exercise list --all, and keeps nothing from the first try.
func TestSearchStartsAgainWhenThePageCountChanges(t *testing.T) {
	ids, requested, err := searchPages(t, 20, []searchReply{
		{page: 1, pageCount: 2, ids: []string{"A", "B"}},
		{page: 2, pageCount: 3, ids: []string{"B", "C"}},
		{page: 1, pageCount: 3, ids: []string{"NEW", "A"}},
		{page: 2, pageCount: 3, ids: []string{"B", "C"}},
		{page: 3, pageCount: 3, ids: []string{"D"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"NEW", "A", "B", "C", "D"}, ids)
	assert.Equal(t, []string{"1", "2", "1", "2", "3"}, requested)
}
