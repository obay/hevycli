package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
		"GET /routine_folders/42": folderJSON,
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
	assert.Equal(t, "Push", got.Title)

	created, err := c.CreateRoutineFolder(&CreateRoutineFolderRequest{})
	require.NoError(t, err)
	assert.Equal(t, 42, created.ID)
}

func TestGetExerciseTemplate(t *testing.T) {
	srv := newJSONServer(t, map[string]string{
		"GET /exercise_templates/79D0BB3A": `{"id":"79D0BB3A","title":"Bench Press (Barbell)","type":"weight_reps","primary_muscle_group":"chest","secondary_muscle_groups":["triceps"],"equipment":"barbell","is_custom":false}`,
	})

	got, err := NewClient("k", WithBaseURL(srv.URL)).GetExerciseTemplate("79D0BB3A")
	require.NoError(t, err)
	assert.Equal(t, "79D0BB3A", got.ID)
	assert.Equal(t, "Bench Press (Barbell)", got.Title)
	assert.Equal(t, []string{"triceps"}, got.SecondaryMuscleGroups)
}

// An ID with URL syntax in it must not reach another endpoint.
func TestGetExerciseTemplate_EscapesID(t *testing.T) {
	var uri string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri = r.RequestURI
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	_, err := NewClient("k", WithBaseURL(srv.URL)).GetExerciseTemplate("../workouts/w1?x")
	require.ErrorIs(t, err, ErrNotFound)
	assert.Equal(t, "/exercise_templates/..%2Fworkouts%2Fw1%3Fx", uri)
}

// A reply without a record ID is DECODE_ERROR, not an empty record.
func TestGetSingle_NoRecordIsDecodeError(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
	}{
		{"wrapped record", "application/json", `{"routine_folder":{"id":42},"exercise_template":{"id":"42"}}`},
		{"empty object", "application/json", `{}`},
		{"not JSON", "text/html", `<html>maintenance</html>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)
			c := NewClient("k", WithBaseURL(srv.URL))

			var apiErr *APIError
			_, err := c.GetRoutineFolder(42)
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())

			_, err = c.GetExerciseTemplate("42")
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
		})
	}
}

// The same for workouts, which the API returns bare, and routines, which it
// returns as {"routine": {...}}.
func TestGetWorkoutAndRoutine_NoRecordIsDecodeError(t *testing.T) {
	getWorkout := func(c *Client) error { _, err := c.GetWorkout("x1"); return err }
	getRoutine := func(c *Client) error { _, err := c.GetRoutine("x1"); return err }
	tests := []struct {
		name        string
		contentType string
		body        string
		call        func(c *Client) error
	}{
		{"workout empty object", "application/json", `{}`, getWorkout},
		{"workout null", "application/json", `null`, getWorkout},
		{"workout wrapped", "application/json", `{"workout":{"id":"x1","title":"Legs"}}`, getWorkout},
		{"workout not JSON", "text/html", `<html>maintenance</html>`, getWorkout},
		{"routine empty object", "application/json", `{}`, getRoutine},
		{"routine null", "application/json", `{"routine":null}`, getRoutine},
		{"routine without id", "application/json", `{"routine":{"title":"Pull"}}`, getRoutine},
		{"routine bare", "application/json", `{"id":"x1","title":"Pull"}`, getRoutine},
		{"routine not JSON", "text/html", `<html>maintenance</html>`, getRoutine},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			var apiErr *APIError
			require.ErrorAs(t, tt.call(NewClient("k", WithBaseURL(srv.URL))), &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
		})
	}
}

func TestGetRoutineFolder_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	c := NewClient("k", WithBaseURL(srv.URL))

	_, err := c.GetRoutineFolder(404)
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

// TestWriteResponses_RoundTrip checks the write methods against the reply
// shapes the API returns: a one-item array for routine writes (obay/hevycli#2,
// #6) and workout create, and a bare workout for workout update (the spec).
func TestWriteResponses_RoundTrip(t *testing.T) {
	const routine = `{"id":"r1","title":"Pull"}`
	const workout = `{"id":"w1","title":"Legs"}`
	srv := newJSONServer(t, map[string]string{
		"POST /routines":   `{"routine":[` + routine + `]}`,
		"PUT /routines/r1": `{"routine":[` + routine + `]}`,
		"POST /workouts":   `{"workout":[` + workout + `]}`,
		"PUT /workouts/w1": workout,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	tests := []struct {
		name      string
		call      func() (id, title string, err error)
		wantID    string
		wantTitle string
	}{
		{
			name: "create routine",
			call: func() (string, string, error) {
				r, err := c.CreateRoutine(&CreateRoutineRequest{})
				if err != nil {
					return "", "", err
				}
				return r.ID, r.Title, nil
			},
			wantID: "r1", wantTitle: "Pull",
		},
		{
			name: "update routine",
			call: func() (string, string, error) {
				r, err := c.UpdateRoutine("r1", &UpdateRoutineRequest{})
				if err != nil {
					return "", "", err
				}
				return r.ID, r.Title, nil
			},
			wantID: "r1", wantTitle: "Pull",
		},
		{
			name: "create workout",
			call: func() (string, string, error) {
				w, err := c.CreateWorkout(&CreateWorkoutRequest{})
				if err != nil {
					return "", "", err
				}
				return w.ID, w.Title, nil
			},
			wantID: "w1", wantTitle: "Legs",
		},
		{
			name: "update workout",
			call: func() (string, string, error) {
				w, err := c.UpdateWorkout("w1", &UpdateWorkoutRequest{})
				if err != nil {
					return "", "", err
				}
				return w.ID, w.Title, nil
			},
			wantID: "w1", wantTitle: "Legs",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, title, err := tt.call()
			require.NoError(t, err)
			assert.Equal(t, tt.wantID, id)
			assert.Equal(t, tt.wantTitle, title)
		})
	}
}

// TestRequestError_BadWriteShapes checks that write replies with no usable
// record report DECODE_ERROR instead of printing an empty record.
func TestRequestError_BadWriteShapes(t *testing.T) {
	tests := []struct {
		name string
		body string
		call func(c *Client) error
	}{
		{
			name: "create routine empty array",
			body: `{"routine":[]}`,
			call: func(c *Client) error { _, err := c.CreateRoutine(&CreateRoutineRequest{}); return err },
		},
		{
			name: "update routine two items",
			body: `{"routine":[{"id":"r1"},{"id":"r2"}]}`,
			call: func(c *Client) error { _, err := c.UpdateRoutine("r1", &UpdateRoutineRequest{}); return err },
		},
		{
			name: "create workout no record",
			body: `{"title":"x"}`,
			call: func(c *Client) error { _, err := c.CreateWorkout(&CreateWorkoutRequest{}); return err },
		},
		{
			name: "update workout no record",
			body: `{"title":"x"}`,
			call: func(c *Client) error { _, err := c.UpdateWorkout("w1", &UpdateWorkoutRequest{}); return err },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newJSONServer(t, map[string]string{
				"POST /routines":   tt.body,
				"PUT /routines/r1": tt.body,
				"POST /workouts":   tt.body,
				"PUT /workouts/w1": tt.body,
			})
			var apiErr *APIError
			require.ErrorAs(t, tt.call(NewClient("k", WithBaseURL(srv.URL))), &apiErr)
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
	// No server can listen on port 0. The port of a closed server is free again,
	// so another one can take it and answer (HEV-552).
	c := NewClient("k", WithBaseURL("http://127.0.0.1:0"))

	_, err := c.GetRoutineFolders(1, 10)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "NETWORK_ERROR", apiErr.Code())
}

func TestGetWorkoutEvents_MissingEventsIsDecodeError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"page": 1, "page_count": 1, "workout_events": []}`))
	}))
	defer srv.Close()

	_, err := NewClient("k", WithBaseURL(srv.URL)).GetWorkoutEvents(time.Now(), 1, 10)
	require.Error(t, err)
	var apiErr *APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, "DECODE_ERROR", apiErr.Code())
}

func TestGetWorkoutEvents_NonJSONBodyIsDecodeError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html>maintenance</html>`))
	}))
	defer srv.Close()

	_, err := NewClient("k", WithBaseURL(srv.URL)).GetWorkoutEvents(time.Now(), 2, 10)
	require.Error(t, err)
	var apiErr *APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, "DECODE_ERROR", apiErr.Code())
}

func TestGetWorkoutEvents_SinceParam(t *testing.T) {
	var queries []map[string][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"page": 1, "page_count": 0, "events": []}`))
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL))

	_, err := c.GetWorkoutEvents(time.Time{}, 1, 10)
	require.NoError(t, err)
	_, err = c.GetWorkoutEvents(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 1, 10)
	require.NoError(t, err)

	_, err = c.GetWorkoutEvents(time.Date(2025, 1, 1, 0, 0, 0, 0, time.FixedZone("UTC-8", -8*60*60)), 1, 10)
	require.NoError(t, err)

	require.Len(t, queries, 3)
	// The live API returns nothing when since is omitted, so a zero since must
	// be sent as the documented default.
	assert.Equal(t, []string{"1970-01-01T00:00:00Z"}, queries[0]["since"])
	assert.Equal(t, []string{"2025-01-01T00:00:00Z"}, queries[1]["since"])
	assert.Equal(t, []string{"2025-01-01T08:00:00Z"}, queries[2]["since"], "a local time must be sent in UTC")
}
