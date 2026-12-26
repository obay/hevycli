package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every create and update must report DECODE_ERROR when the API answers 200
// without a record, instead of returning an empty record as a success.
func TestWrites_NoRecordIsDecodeError(t *testing.T) {
	writes := map[string]func(c *Client) (any, error){
		"create workout":  func(c *Client) (any, error) { return c.CreateWorkout(&CreateWorkoutRequest{}) },
		"update workout":  func(c *Client) (any, error) { return c.UpdateWorkout("x1", &UpdateWorkoutRequest{}) },
		"create routine":  func(c *Client) (any, error) { return c.CreateRoutine(&CreateRoutineRequest{}) },
		"update routine":  func(c *Client) (any, error) { return c.UpdateRoutine("x1", &UpdateRoutineRequest{}) },
		"create folder":   func(c *Client) (any, error) { return c.CreateRoutineFolder(&CreateRoutineFolderRequest{}) },
		"create exercise": func(c *Client) (any, error) { return c.CreateCustomExercise(&CreateCustomExerciseRequest{}) },
	}
	replies := []struct {
		name        string
		contentType string
		body        string
	}{
		{"HTML page", "text/html", `<html>maintenance</html>`},
		{"empty body", "application/json", ``},
		{"empty object", "application/json", `{}`},
		{"null", "application/json", `null`},
		{"null records", "application/json", `{"workout":null,"routine":null,"routine_folder":null,"exercise_template":null}`},
		{"records without id", "application/json", `{"workout":{"title":"T"},"routine":{"title":"T"},"routine_folder":{"title":"T"},"exercise_template":{"title":"T"}}`},
		{"bare record without id", "application/json", `{"title":"T"}`},
	}
	for name, write := range writes {
		for _, reply := range replies {
			t.Run(name+"/"+reply.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Type", reply.contentType)
					_, _ = w.Write([]byte(reply.body))
				}))
				t.Cleanup(srv.Close)

				_, err := write(NewClient("k", WithBaseURL(srv.URL)))
				var apiErr *APIError
				require.ErrorAs(t, err, &apiErr)
				assert.Equal(t, "DECODE_ERROR", apiErr.Code())
				assert.NotContains(t, apiErr.Error(), "failed to", "the caller says what failed")
			})
		}
	}
}

// The API spec returns a created folder bare. Rejecting replies without a
// record must not reject that one. The wrapped shape stays accepted.
func TestCreateRoutineFolder_ReplyShapes(t *testing.T) {
	for name, body := range map[string]string{
		"bare (spec)": folderJSON,
		"wrapped":     `{"routine_folder":` + folderJSON + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			srv := newJSONServer(t, map[string]string{"POST /routine_folders": body})

			got, err := NewClient("k", WithBaseURL(srv.URL)).CreateRoutineFolder(&CreateRoutineFolderRequest{})
			require.NoError(t, err)
			assert.Equal(t, 42, got.ID)
			assert.Equal(t, "Push", got.Title)
		})
	}
}

// The API spec answers an exercise create with only {"id": <integer>}, while
// template IDs are strings everywhere else.
func TestCreateCustomExercise_ReplyShapes(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantID    string
		wantTitle string
	}{
		{"integer id only (spec)", `{"id":123}`, "123", ""},
		{"string id only", `{"id":"79D0BB3A"}`, "79D0BB3A", ""},
		{"bare", `{"id":"79D0BB3A","title":"Bench"}`, "79D0BB3A", "Bench"},
		{"wrapped", `{"exercise_template":{"id":"79D0BB3A","title":"Bench"}}`, "79D0BB3A", "Bench"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newJSONServer(t, map[string]string{"POST /exercise_templates": tt.body})

			got, err := NewClient("k", WithBaseURL(srv.URL)).CreateCustomExercise(&CreateCustomExerciseRequest{})
			require.NoError(t, err)
			assert.Equal(t, tt.wantID, got.ID)
			assert.Equal(t, tt.wantTitle, got.Title)
		})
	}
}
