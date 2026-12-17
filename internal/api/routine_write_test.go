package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// routineWriteJSON is a routine in the shape POST /v1/routines and PUT /v1/routines/{id} return it
// (GitHub issues #2 and #6).
const routineWriteJSON = `{
  "id": "b459cba5-cd6d-463c-abd6-54f8eafcadcb",
  "title": "Next Chest Workout",
  "folder_id": 2607603,
  "updated_at": "2026-03-29T14:05:11.123Z",
  "created_at": "2026-03-29T14:05:11.123Z",
  "exercises": [
    {
      "index": 0,
      "title": "Bench Press (Barbell)",
      "rest_seconds": 150,
      "notes": "2 warm-up sets, then 3 work sets.",
      "exercise_template_id": "79D0BB3A",
      "superset_id": null,
      "sets": [
        {"index": 0, "type": "warmup", "weight_kg": null, "reps": 15, "distance_meters": null, "duration_seconds": null, "rpe": null, "custom_metric": null},
        {"index": 1, "type": "normal", "weight_kg": null, "reps": 10, "distance_meters": null, "duration_seconds": null, "rpe": null, "custom_metric": null}
      ]
    }
  ]
}`

func assertRoutineWrite(t *testing.T, r *Routine) {
	t.Helper()
	require.NotNil(t, r)
	assert.Equal(t, "b459cba5-cd6d-463c-abd6-54f8eafcadcb", r.ID)
	assert.Equal(t, "Next Chest Workout", r.Title)
	assert.Equal(t, intPtr(2607603), r.FolderID)
	assert.Equal(t, time.Date(2026, 3, 29, 14, 5, 11, 123000000, time.UTC), r.CreatedAt.UTC())
	require.Len(t, r.Exercises, 1)
	assert.Len(t, r.Exercises[0].Sets, 2)
}

// Criterion: create and update decode the {"routine": [ {...} ]} response the API really returns,
// and still accept a single {"routine": {...}} object.
func TestRoutineWrite_DecodesArrayAndObject(t *testing.T) {
	shapes := map[string]string{
		"array (as the API returns it)": `{"routine":[` + routineWriteJSON + `]}`,
		"single object":                 `{"routine":` + routineWriteJSON + `}`,
	}
	for name, body := range shapes {
		t.Run(name, func(t *testing.T) {
			srv := newJSONServer(t, map[string]string{
				"POST /routines": body,
				"PUT /routines/b459cba5-cd6d-463c-abd6-54f8eafcadcb": body,
			})
			c := NewClient("k", WithBaseURL(srv.URL))

			created, err := c.CreateRoutine(&CreateRoutineRequest{Routine: CreateRoutineData{Title: "Next Chest Workout"}})
			require.NoError(t, err)
			assertRoutineWrite(t, created)

			updated, err := c.UpdateRoutine("b459cba5-cd6d-463c-abd6-54f8eafcadcb", &UpdateRoutineRequest{Routine: UpdateRoutineData{Title: "Next Chest Workout"}})
			require.NoError(t, err)
			assertRoutineWrite(t, updated)
		})
	}
}

// Criterion: a response with no routine in it is a DECODE_ERROR, not a zero-value routine reported as success.
func TestRoutineWrite_EmptyOrMissingRoutineIsDecodeError(t *testing.T) {
	for name, body := range map[string]string{
		"empty array": `{"routine":[]}`,
		"null":        `{"routine":null}`,
		"missing":     `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			srv := newJSONServer(t, map[string]string{
				"POST /routines":   body,
				"PUT /routines/r1": body,
			})
			c := NewClient("k", WithBaseURL(srv.URL))

			_, err := c.CreateRoutine(&CreateRoutineRequest{})
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())

			_, err = c.UpdateRoutine("r1", &UpdateRoutineRequest{})
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "DECODE_ERROR", apiErr.Code())
		})
	}
}

// Criterion (GitHub #2, folder_id): with no folder given, create sends "folder_id": null, which the API documents
// as "put the routine in My Routines". Omitting the key is what the API rejects with
// "Invalid routine folder id: undefined".
func TestCreateRoutine_SendsFolderID(t *testing.T) {
	tests := []struct {
		name   string
		folder *int
		want   any
	}{
		{"unset sends explicit null", nil, nil},
		{"set sends the integer", intPtr(2607603), float64(2607603)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got map[string]map[string]any
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				require.NoError(t, json.Unmarshal(raw, &got))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"routine":[` + routineWriteJSON + `]}`))
			}))
			t.Cleanup(srv.Close)
			c := NewClient("k", WithBaseURL(srv.URL))

			_, err := c.CreateRoutine(&CreateRoutineRequest{Routine: CreateRoutineData{Title: "T", FolderID: tt.folder}})
			require.NoError(t, err)
			v, present := got["routine"]["folder_id"]
			assert.True(t, present, "folder_id key must be present in the request body")
			assert.Equal(t, tt.want, v)
		})
	}
}
