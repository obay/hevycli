package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newJSONServer serves raw JSON bodies keyed by "METHOD path". Fixtures are raw strings so that wrong Go types cannot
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
	type seen struct{ method, path, body string }
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, seen{r.Method, r.URL.Path, string(b)})
		if r.URL.Path == "/routine_folders/404" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"routine_folder":` + folderJSON + `}`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient("k", WithBaseURL(srv.URL))

	updated, err := c.UpdateRoutineFolder(42, &UpdateRoutineFolderRequest{})
	require.NoError(t, err)
	assert.Equal(t, 42, updated.ID)
	require.NoError(t, c.DeleteRoutineFolder(42))

	require.Len(t, got, 2)
	assert.Equal(t, "PUT", got[0].method)
	assert.Equal(t, "/routine_folders/42", got[0].path)
	assert.NotEmpty(t, got[0].body)
	assert.Equal(t, seen{"DELETE", "/routine_folders/42", ""}, got[1])

	_, err = c.GetRoutineFolder(404)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "NOT_FOUND", apiErr.Code())
}

func TestRequestError_Decode(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"wrong type object", `{"routine_folders":[{"id":{}}]}`},
		{"string id into int", `{"routine_folders":[{"id":"abc"}]}`},
		{"truncated json", `{"routine_folders":[`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newJSONServer(t, map[string]string{"GET /routine_folders": tt.body})
			c := NewClient("k", WithBaseURL(srv.URL))

			_, err := c.GetRoutineFolders(1, 10)
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
			assert.Contains(t, apiErr.Error(), "decoding response")
		})
	}
}

func TestRequestError_DecodeAcrossMethods(t *testing.T) {
	const bad = `{"routine":{"id":{}}}`
	srv := newJSONServer(t, map[string]string{
		"GET /routines/r1": bad,
		"POST /routines":   bad,
		"PUT /routines/r1": bad,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	calls := map[string]func() error{
		"get":  func() error { _, err := c.GetRoutine("r1"); return err },
		"post": func() error { _, err := c.CreateRoutine(&CreateRoutineRequest{}); return err },
		"put":  func() error { _, err := c.UpdateRoutine("r1", &UpdateRoutineRequest{}); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var apiErr *APIError
			require.ErrorAs(t, call(), &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
		})
	}
}

func TestRequestError_CustomUnmarshalerIsDecode(t *testing.T) {
	srv := newJSONServer(t, map[string]string{
		"GET /routines/r1": `{"routine":{"id":"r1","created_at":"not-a-time"}}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	_, err := c.GetRoutine("r1")
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "DECODE_ERROR", apiErr.Code())
}

func TestRequestError_BodyReadStaysNetwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte(`{"routine_folders":`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient("k", WithBaseURL(srv.URL))

	_, err := c.GetRoutineFolders(1, 10)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "NETWORK_ERROR", apiErr.Code())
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
