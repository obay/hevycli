package workout

import (
	"fmt"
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

// eventPages holds raw GET /workouts/events bodies by page number, in the
// shape the Hevy API returns: an "events" array of updated events (with the
// full workout) and deleted events (with id and deleted_at).
var eventPages = map[int]string{
	1: `{"page": 1, "page_count": 3, "events": [
		{"type": "updated", "workout": {"id": "w1", "title": "Push", "start_time": "2026-12-01T10:00:00Z", "end_time": "2026-12-01T11:00:00Z", "created_at": "2026-12-01T11:00:00Z", "updated_at": "2026-12-05T08:00:00Z", "exercises": []}},
		{"type": "deleted", "id": "w2", "deleted_at": "2026-12-04T09:30:00Z"}
	]}`,
	2: `{"page": 2, "page_count": 3, "events": [
		{"type": "updated", "workout": {"id": "w3", "title": "Pull", "start_time": "2026-11-20T10:00:00Z", "end_time": "2026-11-20T11:00:00Z", "created_at": "2026-11-20T11:00:00Z", "updated_at": "2026-11-21T08:00:00Z", "exercises": []}}
	]}`,
	3: `{"page": 3, "page_count": 3, "events": [
		{"type": "deleted", "id": "w4", "deleted_at": "2026-11-01T07:00:00Z"}
	]}`,
}

// newEventsClient serves eventPages and records the page and pageSize of
// every request.
func newEventsClient(t *testing.T) (*api.Client, *[]string) {
	t.Helper()
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/workouts/events" {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		requests = append(requests, fmt.Sprintf("page=%s pageSize=%s", r.URL.Query().Get("page"), r.URL.Query().Get("pageSize")))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		body, ok := eventPages[page]
		if !ok {
			body = `{"page": ` + strconv.Itoa(page) + `, "page_count": 3, "events": []}`
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("test-key", api.WithBaseURL(srv.URL)), &requests
}

func TestFetchEvents_AllPages(t *testing.T) {
	client, requests := newEventsClient(t)

	res, err := fetchEvents(client, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), true, 1, 5)
	require.NoError(t, err)

	assert.Equal(t, []string{"page=1 pageSize=10", "page=2 pageSize=10", "page=3 pageSize=10"}, *requests)
	assert.Equal(t, 3, res.Page)
	assert.Equal(t, 3, res.PageCount)
	require.Len(t, res.WorkoutEvents, 4)

	var ids []string
	for _, e := range res.WorkoutEvents {
		ids = append(ids, e.WorkoutID())
	}
	assert.Equal(t, []string{"w1", "w2", "w3", "w4"}, ids)
}

func TestFetchEvents_SinglePage(t *testing.T) {
	client, requests := newEventsClient(t)

	res, err := fetchEvents(client, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), false, 2, 7)
	require.NoError(t, err)

	assert.Equal(t, []string{"page=2 pageSize=7"}, *requests)
	assert.Equal(t, 2, res.Page)
	require.Len(t, res.WorkoutEvents, 1)
	assert.Equal(t, "w3", res.WorkoutEvents[0].WorkoutID())
}

func TestFetchEvents_EmptyPageCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"page": 1, "page_count": 0, "events": []}`))
	}))
	t.Cleanup(srv.Close)
	client := api.NewClient("test-key", api.WithBaseURL(srv.URL))

	res, err := fetchEvents(client, time.Now(), true, 1, 10)
	require.NoError(t, err)
	assert.Empty(t, res.WorkoutEvents)
}

func TestFilterEventsByType_AfterAllPages(t *testing.T) {
	client, _ := newEventsClient(t)
	res, err := fetchEvents(client, time.Now(), true, 1, 10)
	require.NoError(t, err)

	deleted := filterEventsByType(res.WorkoutEvents, "deleted")
	require.Len(t, deleted, 2, "deleted events from pages 1 and 3")
	assert.Equal(t, "w2", deleted[0].WorkoutID())
	assert.Equal(t, "w4", deleted[1].WorkoutID())

	updated := filterEventsByType(res.WorkoutEvents, "updated")
	require.Len(t, updated, 2)
	assert.Equal(t, "Pull", updated[1].Workout.Title)

	assert.Len(t, filterEventsByType(res.WorkoutEvents, ""), 4)
}

func TestFilterEventsByType_NeverNil(t *testing.T) {
	got := filterEventsByType(nil, "updated")
	require.NotNil(t, got)
	assert.Empty(t, got)
}

func TestValidateEventsFlags(t *testing.T) {
	tests := []struct {
		name      string
		all       bool
		limit     int
		page      int
		eventType string
		wantErr   string
	}{
		{name: "defaults", limit: 10, page: 1},
		{name: "updated", limit: 1, page: 3, eventType: "updated"},
		{name: "deleted", limit: 5, page: 1, eventType: "deleted"},
		{name: "limit too big", limit: 11, page: 1, wantErr: "invalid --limit 11"},
		{name: "limit zero", limit: 0, page: 1, wantErr: "invalid --limit 0"},
		{name: "page zero", limit: 10, page: 0, wantErr: "invalid --page 0"},
		{name: "unknown type", limit: 10, page: 1, eventType: "update", wantErr: `invalid --type "update"`},
		{name: "all ignores limit and page", all: true, limit: 11, page: 0},
		{name: "all still checks type", all: true, limit: 10, page: 1, eventType: "nope", wantErr: `invalid --type "nope"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEventsFlags(tt.all, tt.limit, tt.page, tt.eventType)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestMergeEventPage_KeepsOneEventPerWorkout(t *testing.T) {
	upd := func(id string) api.WorkoutEvent {
		return api.WorkoutEvent{Type: api.EventTypeUpdated, Workout: &api.Workout{ID: id}}
	}
	del := func(id string) api.WorkoutEvent { return api.WorkoutEvent{Type: api.EventTypeDeleted, ID: id} }

	pos := map[string]int{}
	page1 := mergeEventPage(nil, []api.WorkoutEvent{upd("w1"), upd("w2")}, pos)
	// w2 shifted onto page 2 while paging; w3 is new; two events without a
	// workout ID must both be kept.
	got := mergeEventPage(page1, []api.WorkoutEvent{upd("w2"), del("w3"), {Type: api.EventTypeDeleted}, {Type: api.EventTypeDeleted}}, pos)

	var ids []string
	for _, e := range got {
		ids = append(ids, e.WorkoutID())
	}
	assert.Equal(t, []string{"w1", "w2", "w3", "", ""}, ids)
}

func TestFormatEventTime(t *testing.T) {
	at := time.Date(2026, 12, 4, 9, 30, 0, 0, time.UTC)
	assert.Equal(t, "2026-12-04T09:30:00Z", formatEventTime(api.WorkoutEvent{Type: api.EventTypeDeleted, ID: "w", DeletedAt: &at}, time.RFC3339))
	assert.Equal(t, "", formatEventTime(api.WorkoutEvent{Type: api.EventTypeDeleted, ID: "w"}, time.RFC3339), "missing deleted_at must not print year 0001")
}

func TestSanitizeCell(t *testing.T) {
	assert.Equal(t, "Push  [2J day", sanitizeCell("Push \x1b[2J day"))
	assert.Equal(t, "Legs + Walk — #23", sanitizeCell("Legs + Walk — #23"))
	assert.Equal(t, "a b", sanitizeCell("a\nb"))
}

// TestMergeEventPage_NewerEventOnLaterPage covers a workout deleted while
// --all is paging: its deletion lands on a later page than the stale update
// fetched earlier, and the deletion must win.
func TestMergeEventPage_NewerEventOnLaterPage(t *testing.T) {
	updatedAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	deletedAt := updatedAt.Add(time.Hour)

	pos := map[string]int{}
	page1 := mergeEventPage(nil, []api.WorkoutEvent{
		{Type: api.EventTypeUpdated, Workout: &api.Workout{ID: "w1", UpdatedAt: updatedAt}},
		{Type: api.EventTypeUpdated, Workout: &api.Workout{ID: "w0", UpdatedAt: updatedAt}},
	}, pos)
	got := mergeEventPage(page1, []api.WorkoutEvent{
		{Type: api.EventTypeDeleted, ID: "w1", DeletedAt: &deletedAt},
	}, pos)

	require.Len(t, got, 2)
	assert.Equal(t, api.EventTypeDeleted, got[0].Type, "the newer deletion replaces the stale update")
	assert.Equal(t, "w1", got[0].WorkoutID())
	assert.Equal(t, "w0", got[1].WorkoutID())
	assert.Len(t, filterEventsByType(got, "deleted"), 1)

	// An older event on a later page does not replace the newer one.
	older := updatedAt.Add(-time.Hour)
	got = mergeEventPage(got, []api.WorkoutEvent{
		{Type: api.EventTypeUpdated, Workout: &api.Workout{ID: "w0", UpdatedAt: older}},
	}, pos)
	assert.Equal(t, updatedAt, got[1].Time())
}

func TestSupersedes(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	later := at.Add(time.Hour)
	upd := func(ts time.Time) api.WorkoutEvent {
		return api.WorkoutEvent{Type: api.EventTypeUpdated, Workout: &api.Workout{ID: "w", UpdatedAt: ts}}
	}
	del := func(ts *time.Time) api.WorkoutEvent {
		return api.WorkoutEvent{Type: api.EventTypeDeleted, ID: "w", DeletedAt: ts}
	}

	tests := []struct {
		name string
		a, b api.WorkoutEvent
		want bool
	}{
		{name: "later update wins", a: upd(later), b: upd(at), want: true},
		{name: "earlier update loses", a: upd(at), b: upd(later), want: false},
		{name: "later deletion wins", a: del(&later), b: upd(at), want: true},
		{name: "untimed deletion beats timed update", a: del(nil), b: upd(later), want: true},
		{name: "timed update never beats untimed deletion", a: upd(later), b: del(nil), want: false},
		{name: "deletion wins a tie", a: del(&at), b: upd(at), want: true},
		{name: "update loses a tie", a: upd(at), b: del(&at), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, supersedes(tt.a, tt.b))
		})
	}
}

func TestSortEventsNewestFirst(t *testing.T) {
	ts := func(h int) *api.Workout {
		return &api.Workout{ID: fmt.Sprintf("w%d", h), UpdatedAt: time.Date(2026, 12, 1, h, 0, 0, 0, time.UTC)}
	}
	events := []api.WorkoutEvent{
		{Type: api.EventTypeUpdated, Workout: ts(9)},
		{Type: api.EventTypeDeleted, ID: "untimed"},
		{Type: api.EventTypeUpdated, Workout: ts(12)}, // replaced in place by a newer event
		{Type: api.EventTypeUpdated, Workout: ts(10)},
	}
	sortEventsNewestFirst(events)

	var ids []string
	for _, e := range events {
		ids = append(ids, e.WorkoutID())
	}
	assert.Equal(t, []string{"w12", "w10", "w9", "untimed"}, ids)
}

func TestFetchEvents_WrongPageIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Always answer with page 1, even when page 2 is requested.
		_, _ = w.Write([]byte(eventPages[1]))
	}))
	t.Cleanup(srv.Close)

	_, err := fetchEvents(api.NewClient("k", api.WithBaseURL(srv.URL)), time.Now(), true, 1, 10)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requested page 2 of workout events but the API returned page 1")
}

// TestEventsFetchModes checks the flag rules: exactly one of --since, --all
// or --page/--limit must be given, and they cannot be combined.
func TestEventsFetchModes(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "since", args: []string{"--since", "2025-01-01"}},
		{name: "all", args: []string{"--all"}},
		{name: "page", args: []string{"--page", "2"}},
		{name: "limit", args: []string{"--limit", "5"}},
		{name: "page and limit", args: []string{"--page", "2", "--limit", "5"}},
		{name: "type with since", args: []string{"--since", "2025-01-01", "--type", "deleted"}},
		{name: "none", args: nil, wantErr: "at least one of the flags in the group [since all page limit] is required"},
		{name: "type only", args: []string{"--type", "updated"}, wantErr: "at least one of the flags"},
		{name: "since and all", args: []string{"--since", "2025-01-01", "--all"}, wantErr: "[all since] were all set"},
		{name: "since and page", args: []string{"--since", "2025-01-01", "--page", "2"}, wantErr: "[page since] were all set"},
		{name: "all and limit", args: []string{"--all", "--limit", "5"}, wantErr: "[all limit] were all set"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{
				Use:           "events",
				SilenceUsage:  true,
				SilenceErrors: true,
				RunE:          func(*cobra.Command, []string) error { return nil },
			}
			registerEventsFlags(cmd)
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
