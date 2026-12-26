package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-108: an ID is one path segment. A "/", "?", "#" or "%" in it must not
// change which endpoint is called, least of all for an update.
func TestWorkoutAndRoutine_EscapeID(t *testing.T) {
	const (
		workout = `{"id":"w1","title":"T"}`
		routine = `{"id":"r1","title":"T"}`
	)
	calls := []struct {
		name  string
		route string
		body  string
		call  func(c *Client, id string) error
	}{
		{"get workout", "GET /workouts/", workout, func(c *Client, id string) error {
			_, err := c.GetWorkout(id)
			return err
		}},
		{"update workout", "PUT /workouts/", `{"workout":` + workout + `}`, func(c *Client, id string) error {
			_, err := c.UpdateWorkout(id, &UpdateWorkoutRequest{})
			return err
		}},
		{"get routine", "GET /routines/", `{"routine":` + routine + `}`, func(c *Client, id string) error {
			_, err := c.GetRoutine(id)
			return err
		}},
		{"update routine", "PUT /routines/", `{"routine":` + routine + `}`, func(c *Client, id string) error {
			_, err := c.UpdateRoutine(id, &UpdateRoutineRequest{})
			return err
		}},
	}
	ids := []struct{ name, id, want string }{
		{"slash", "a/b", "a%2Fb"},
		{"parent path", "../routines/x", "..%2Froutines%2Fx"},
		{"query", "a?page=2", "a%3Fpage=2"},
		{"fragment", "a#b", "a%23b"},
		{"percent", "a%2Fb", "a%252Fb"},
		{"plain UUID", "b459cba5-cd6d-463c-abd6-54f8eafcadcb", "b459cba5-cd6d-463c-abd6-54f8eafcadcb"},
	}
	for _, c := range calls {
		for _, id := range ids {
			t.Run(c.name+"/"+id.name, func(t *testing.T) {
				var got []string
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					got = append(got, r.Method+" "+r.RequestURI)
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(c.body))
				}))
				t.Cleanup(srv.Close)

				require.NoError(t, c.call(NewClient("k", WithBaseURL(srv.URL)), id.id))
				assert.Equal(t, []string{c.route + id.want}, got)
			})
		}
	}
}
