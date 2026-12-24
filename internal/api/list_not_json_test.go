package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-184, HEV-65: a 200 reply that is not marked as JSON is never decoded. It
// is DECODE_ERROR, not an account without workouts, routines, folders or exercises.
func TestListCalls_NotJSONIsDecodeError(t *testing.T) {
	calls := []struct {
		name string
		body string
		call func(*Client) error
	}{
		{"GetWorkouts", `{"page":1,"page_count":1,"workouts":[{"id":"w1"}]}`,
			func(c *Client) error { _, err := c.GetWorkouts(1, 10); return err }},
		{"GetAllWorkouts", `{"page":1,"page_count":1,"workouts":[{"id":"w1"}]}`,
			func(c *Client) error { _, err := c.GetAllWorkouts(); return err }},
		{"GetRoutines", `{"page":1,"page_count":1,"routines":[{"id":"r1"}]}`,
			func(c *Client) error { _, err := c.GetRoutines(1, 10); return err }},
		{"GetRoutineFolders", `{"page":1,"page_count":1,"routine_folders":[{"id":1}]}`,
			func(c *Client) error { _, err := c.GetRoutineFolders(1, 10); return err }},
		{"GetExerciseTemplates", `{"page":1,"page_count":1,"exercise_templates":[{"id":"T1"}]}`,
			func(c *Client) error { _, err := c.GetExerciseTemplates(1, 10); return err }},
	}
	for _, tt := range calls {
		replies := []struct {
			name        string
			contentType []string // nil sends no Content-Type header
			body        string
		}{
			{"JSON without a Content-Type", nil, tt.body},
			{"JSON marked as text", []string{"text/plain"}, tt.body},
			{"HTML page", []string{"text/html"}, `<html>maintenance</html>`},
			{"empty body without a Content-Type", nil, ``},
		}
		for _, reply := range replies {
			t.Run(tt.name+"/"+reply.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.Header()["Content-Type"] = reply.contentType
					_, _ = w.Write([]byte(reply.body))
				}))
				t.Cleanup(srv.Close)

				err := tt.call(NewClient("k", WithBaseURL(srv.URL)))
				var apiErr *APIError
				require.ErrorAs(t, err, &apiErr)
				assert.Equal(t, "DECODE_ERROR", apiErr.Code())
			})
		}
	}
}

// An account without any records is still a valid, empty list.
func TestListCalls_EmptyAccountIsNotAnError(t *testing.T) {
	srv := newJSONServer(t, map[string]string{
		"GET /workouts":           `{"page":1,"page_count":0,"workouts":[]}`,
		"GET /routines":           `{"page":1,"page_count":0,"routines":[]}`,
		"GET /routine_folders":    `{"page":1,"page_count":0,"routine_folders":[]}`,
		"GET /exercise_templates": `{"page":1,"page_count":0,"exercise_templates":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL))

	workouts, err := c.GetWorkouts(1, 10)
	require.NoError(t, err)
	assert.Empty(t, workouts.Workouts)
	routines, err := c.GetRoutines(1, 10)
	require.NoError(t, err)
	assert.Empty(t, routines.Routines)
	folders, err := c.GetRoutineFolders(1, 10)
	require.NoError(t, err)
	assert.Empty(t, folders.RoutineFolders)
	templates, err := c.GetExerciseTemplates(1, 10)
	require.NoError(t, err)
	assert.Empty(t, templates.ExerciseTemplates)
}
