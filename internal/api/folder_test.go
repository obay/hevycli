package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newJSONServer serves raw JSON bodies keyed by "METHOD path" and records the
// requests it receives. Fixtures are raw strings so that wrong Go types cannot
// round-trip unnoticed.
func newJSONServer(t *testing.T, routes map[string]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

const folderJSON = `{"id":42,"title":"Push","index":1,"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-02T00:00:00Z"}`

func TestRoutineFolderIDDecode(t *testing.T) {
	routineWith := func(folder string) string {
		return `{"id":"r1","title":"T","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","exercises":[]` + folder + `}`
	}
	tests := []struct {
		name   string
		folder string
		want   *int
	}{
		{"numeric", `,"folder_id":42`, intPtr(42)},
		{"null", `,"folder_id":null`, nil},
		{"missing", ``, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := routineWith(tt.folder)
			srv := newJSONServer(t, map[string]string{
				"GET /routines":    `{"page":1,"page_count":1,"routines":[` + r + `]}`,
				"GET /routines/r1": `{"routine":` + r + `}`,
			})
			c := NewClient("k", WithBaseURL(srv.URL))

			list, err := c.GetRoutines(1, 10)
			require.NoError(t, err)
			require.Len(t, list.Routines, 1)
			assert.Equal(t, tt.want, list.Routines[0].FolderID)

			one, err := c.GetRoutine("r1")
			require.NoError(t, err)
			assert.Equal(t, tt.want, one.FolderID)
		})
	}
}

func intPtr(i int) *int { return &i }

func TestRoutineFolderDecode(t *testing.T) {
	srv := newJSONServer(t, map[string]string{
		"GET /routine_folders":    `{"page":1,"page_count":1,"routine_folders":[` + folderJSON + `]}`,
		"GET /routine_folders/42": `{"routine_folder":` + folderJSON + `}`,
		"POST /routine_folders":   `{"routine_folder":` + folderJSON + `}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	list, err := c.GetRoutineFolders(1, 10)
	require.NoError(t, err)
	require.Len(t, list.RoutineFolders, 1)
	assert.Equal(t, 42, list.RoutineFolders[0].ID)

	got, err := c.GetRoutineFolder(42)
	require.NoError(t, err)
	assert.Equal(t, 42, got.ID)

	created, err := c.CreateRoutineFolder(&CreateRoutineFolderRequest{})
	require.NoError(t, err)
	assert.Equal(t, 42, created.ID)
}

func TestRoutineFolderRequests(t *testing.T) {
	srv := newJSONServer(t, map[string]string{
		"GET /routine_folders/42":    `{"routine_folder":` + folderJSON + `}`,
		"PUT /routine_folders/42":    `{"routine_folder":` + folderJSON + `}`,
		"DELETE /routine_folders/42": `{}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	_, err := c.GetRoutineFolder(42)
	require.NoError(t, err)

	updated, err := c.UpdateRoutineFolder(42, &UpdateRoutineFolderRequest{})
	require.NoError(t, err)
	assert.Equal(t, 42, updated.ID)

	require.NoError(t, c.DeleteRoutineFolder(42))
}

func TestRequestError_Decode(t *testing.T) {
	srv := newJSONServer(t, map[string]string{
		"GET /routine_folders": `{"routine_folders":[{"id":{}}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	_, err := c.GetRoutineFolders(1, 10)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "DECODE_ERROR", apiErr.Code())
	assert.Contains(t, apiErr.Error(), "decoding response")
}

func TestRequestError_Network(t *testing.T) {
	srv := newJSONServer(t, nil)
	url := srv.URL
	srv.Close()
	c := NewClient("k", WithBaseURL(url))

	_, err := c.GetRoutineFolders(1, 10)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "NETWORK_ERROR", apiErr.Code())
}
