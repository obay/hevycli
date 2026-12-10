package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkout_Duration(t *testing.T) {
	workout := Workout{
		StartTime: time.Date(2024, 12, 17, 10, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2024, 12, 17, 11, 15, 0, 0, time.UTC),
	}

	duration := workout.Duration()
	assert.Equal(t, 75*time.Minute, duration)
}

func TestWorkout_ExerciseCount(t *testing.T) {
	workout := Workout{
		Exercises: []Exercise{
			{Title: "Bench Press"},
			{Title: "Squat"},
			{Title: "Deadlift"},
		},
	}

	assert.Equal(t, 3, workout.ExerciseCount())
}

func TestWorkout_TotalSets(t *testing.T) {
	workout := Workout{
		Exercises: []Exercise{
			{
				Title: "Bench Press",
				Sets: []Set{
					{Index: 0, SetType: SetTypeWarmup},
					{Index: 1, SetType: SetTypeNormal},
					{Index: 2, SetType: SetTypeNormal},
				},
			},
			{
				Title: "Squat",
				Sets: []Set{
					{Index: 0, SetType: SetTypeNormal},
					{Index: 1, SetType: SetTypeNormal},
				},
			},
		},
	}

	assert.Equal(t, 5, workout.TotalSets())
}

func TestSetType_Values(t *testing.T) {
	assert.Equal(t, SetType("normal"), SetTypeNormal)
	assert.Equal(t, SetType("warmup"), SetTypeWarmup)
	assert.Equal(t, SetType("dropset"), SetTypeDropset)
	assert.Equal(t, SetType("failure"), SetTypeFailure)
}

func TestEventType_Values(t *testing.T) {
	assert.Equal(t, EventType("updated"), EventTypeUpdated)
	assert.Equal(t, EventType("deleted"), EventTypeDeleted)
}

// routineAPIBody mirrors the routine in a GET /routines/{id} response, including
// the fields an update must carry back: rest_seconds, custom_metric, rep_range
// and a whole-number distance_meters (the request types take whole meters).
const routineAPIBody = `{
	"id": "r1",
	"title": "Pull",
	"folder_id": 42,
	"created_at": "2025-06-16T17:49:17.532Z",
	"updated_at": "2025-12-07T07:16:13.092Z",
	"exercises": [{
		"index": 0,
		"title": "Sled Push",
		"notes": "keep hips low",
		"exercise_template_id": "ABC123",
		"superset_id": null,
		"rest_seconds": 120,
		"sets": [{
			"index": 0,
			"type": "normal",
			"weight_kg": 40.5,
			"reps": null,
			"distance_meters": 30,
			"duration_seconds": 45,
			"custom_metric": 7.5,
			"rep_range": {"start": 8, "end": 12.5}
		}]
	}]
}`

// routineResponseForms wraps routineAPIBody in each shape RoutineResponse must
// accept: the wrapped object (the spec) and the one-item array the API returns
// for create and update.
var routineResponseForms = map[string]string{
	"object": `{"routine": ` + routineAPIBody + `}`,
	"array":  `{"routine": [` + routineAPIBody + `]}`,
}

func TestRoutineDecode_KeepsUpdateFields(t *testing.T) {
	for name, data := range routineResponseForms {
		t.Run(name, func(t *testing.T) {
			testRoutineDecodeKeepsUpdateFields(t, data)
		})
	}
}

func testRoutineDecodeKeepsUpdateFields(t *testing.T, data string) {
	t.Helper()
	var resp RoutineResponse
	require.NoError(t, json.Unmarshal([]byte(data), &resp))

	ex := resp.Routine.Exercises[0]
	require.NotNil(t, ex.RestSeconds)
	assert.Equal(t, 120, *ex.RestSeconds)

	set := ex.Sets[0]
	require.NotNil(t, set.CustomMetric)
	assert.Equal(t, 7.5, *set.CustomMetric)
	require.NotNil(t, set.RepRange)
	require.NotNil(t, set.RepRange.Start)
	assert.Equal(t, 8.0, *set.RepRange.Start)
	require.NotNil(t, set.DistanceMeters)
	assert.Equal(t, 30.0, *set.DistanceMeters)
}

// TestRoutineGetEditUpdate_RoundTrip covers the get-edit-update workflow:
// the JSON hevycli prints for a routine must decode into an update request
// without dropping fields, because PUT /routines/{id} replaces the routine.
func TestRoutineGetEditUpdate_RoundTrip(t *testing.T) {
	for name, data := range routineResponseForms {
		t.Run(name, func(t *testing.T) {
			testRoutineGetEditUpdateRoundTrip(t, data)
		})
	}
}

func testRoutineGetEditUpdateRoundTrip(t *testing.T, data string) {
	t.Helper()
	var resp RoutineResponse
	require.NoError(t, json.Unmarshal([]byte(data), &resp))

	printed, err := json.Marshal(resp.Routine)
	require.NoError(t, err)

	var update UpdateRoutineData
	require.NoError(t, json.Unmarshal(printed, &update))

	require.NotNil(t, update.FolderID, "folder_id must reach the update request")
	assert.Equal(t, 42, *update.FolderID)

	ex := update.Exercises[0]
	require.NotNil(t, ex.RestSeconds)
	assert.Equal(t, 120, *ex.RestSeconds)
	require.NotNil(t, ex.Notes)
	assert.Equal(t, "keep hips low", *ex.Notes)

	set := ex.Sets[0]
	require.NotNil(t, set.DistanceMeters)
	assert.Equal(t, 30, *set.DistanceMeters)
	require.NotNil(t, set.CustomMetric)
	assert.Equal(t, 7.5, *set.CustomMetric)
	require.NotNil(t, set.DurationSeconds)
	assert.Equal(t, 45, *set.DurationSeconds)
	require.NotNil(t, set.RepRange, "rep_range must reach the update request")
	require.NotNil(t, set.RepRange.End)
	assert.Equal(t, 12.5, *set.RepRange.End)

	// Check the wrapped PUT body the CLI actually sends.
	body := putBody(t, UpdateRoutineRequest{Routine: update}, "routine")
	assert.Equal(t, 42.0, body["folder_id"])
	bodyEx := body["exercises"].([]any)[0].(map[string]any)
	assert.Equal(t, 120.0, bodyEx["rest_seconds"])
	bodySet := bodyEx["sets"].([]any)[0].(map[string]any)
	assert.Equal(t, map[string]any{"start": 8.0, "end": 12.5}, bodySet["rep_range"])
	assert.Equal(t, 30.0, bodySet["distance_meters"])
	assert.Equal(t, 7.5, bodySet["custom_metric"])
}

// TestWorkoutGetEditUpdate_RoundTrip is the workout counterpart: a whole-number
// distance and a custom metric must survive into an update request.
func TestWorkoutGetEditUpdate_RoundTrip(t *testing.T) {
	const workoutAPIJSON = `{
		"id": "w1",
		"title": "Conditioning",
		"start_time": "2025-07-01T10:00:00Z",
		"end_time": "2025-07-01T11:00:00Z",
		"created_at": "2025-07-01T11:00:00Z",
		"updated_at": "2025-07-01T11:00:00Z",
		"exercises": [{
			"index": 0,
			"title": "Rowing",
			"exercise_template_id": "ROW1",
			"sets": [{"index": 0, "type": "normal", "distance_meters": 500, "custom_metric": 22.0, "rpe": 8}]
		}]
	}`

	var w Workout
	require.NoError(t, json.Unmarshal([]byte(workoutAPIJSON), &w))

	printed, err := json.Marshal(w)
	require.NoError(t, err)

	var update UpdateWorkoutData
	require.NoError(t, json.Unmarshal(printed, &update))

	set := update.Exercises[0].Sets[0]
	require.NotNil(t, set.DistanceMeters)
	assert.Equal(t, 500, *set.DistanceMeters)
	require.NotNil(t, set.CustomMetric)
	assert.Equal(t, 22.0, *set.CustomMetric)
	require.NotNil(t, set.RPE)
	assert.Equal(t, 8.0, *set.RPE)

	private := true
	update.IsPrivate = &private
	body := putBody(t, UpdateWorkoutRequest{Workout: update}, "workout")
	assert.Equal(t, true, body["is_private"])
	bodySet := body["exercises"].([]any)[0].(map[string]any)["sets"].([]any)[0].(map[string]any)
	assert.Equal(t, 500.0, bodySet["distance_meters"])
	assert.Equal(t, 22.0, bodySet["custom_metric"])
}

// putBody marshals an update request and returns the object under key, as the
// API receives it.
func putBody(t *testing.T, req any, key string) map[string]any {
	t.Helper()
	raw, err := json.Marshal(req)
	require.NoError(t, err)
	var wrapped map[string]map[string]any
	require.NoError(t, json.Unmarshal(raw, &wrapped))
	body, ok := wrapped[key]
	require.True(t, ok, "request body has no %q key", key)
	return body
}

func TestRoutineResponse_Shapes(t *testing.T) {
	const r = `{"id":"r1","title":"Pull"}`
	tests := []struct {
		name    string
		data    string
		wantErr string
	}{
		{name: "object", data: `{"routine":` + r + `}`},
		{name: "one-item array", data: `{"routine":[` + r + `]}`},
		{name: "empty array", data: `{"routine":[]}`, wantErr: "has 0 items, want 1"},
		{name: "two items", data: `{"routine":[` + r + `,` + r + `]}`, wantErr: "has 2 items, want 1"},
		{name: "null", data: `{"routine":null}`, wantErr: `has no "routine"`},
		{name: "bare routine", data: r, wantErr: `has no "routine"`},
		{name: "empty object", data: `{"routine":{}}`, wantErr: `has no "id"`},
		{name: "empty item", data: `{"routine":[{}]}`, wantErr: `has no "id"`},
		{name: "null item", data: `{"routine":[null]}`, wantErr: `has no "id"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp RoutineResponse
			err := json.Unmarshal([]byte(tt.data), &resp)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "routine response "+tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "r1", resp.Routine.ID)
			assert.Equal(t, "Pull", resp.Routine.Title)
		})
	}
}

func TestWorkoutResponse_Shapes(t *testing.T) {
	const w = `{"id":"w1","title":"Legs"}`
	tests := []struct {
		name    string
		data    string
		wantErr string
	}{
		{name: "object", data: `{"workout":` + w + `}`},
		{name: "one-item array", data: `{"workout":[` + w + `]}`},
		{name: "bare workout", data: w},
		{name: "null with bare id", data: `{"workout":null,"id":"w1","title":"Legs"}`},
		{name: "empty array", data: `{"workout":[]}`, wantErr: "has 0 items, want 1"},
		{name: "two items", data: `{"workout":[` + w + `,` + w + `]}`, wantErr: "has 2 items, want 1"},
		{name: "null", data: `{"workout":null}`, wantErr: `has no "workout" or "id"`},
		{name: "empty body", data: `{}`, wantErr: `has no "workout" or "id"`},
		{name: "empty item", data: `{"workout":[{}]}`, wantErr: `has no "workout" or "id"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp WorkoutResponse
			err := json.Unmarshal([]byte(tt.data), &resp)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "workout response "+tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "w1", resp.Workout.ID)
			assert.Equal(t, "Legs", resp.Workout.Title)
		})
	}
}

func TestSetDecode_RoundsDecimals(t *testing.T) {
	intPtr := func(n int) *int { return &n }
	tests := []struct {
		name         string
		data         string
		wantReps     *int
		wantDuration *int
	}{
		{name: "whole", data: `{"reps": 8, "duration_seconds": 45}`, wantReps: intPtr(8), wantDuration: intPtr(45)},
		{name: "round down", data: `{"reps": 8.4}`, wantReps: intPtr(8)},
		{name: "half rounds up", data: `{"reps": 8.5, "duration_seconds": 45.5}`, wantReps: intPtr(9), wantDuration: intPtr(46)},
		{name: "null", data: `{"reps": null, "duration_seconds": null}`},
		{name: "missing", data: `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Set
			require.NoError(t, json.Unmarshal([]byte(tt.data), &s))
			assert.Equal(t, tt.wantReps, s.Reps)
			assert.Equal(t, tt.wantDuration, s.DurationSeconds)
		})
	}

	t.Run("other fields unchanged", func(t *testing.T) {
		var s Set
		data := `{"index": 2, "type": "warmup", "weight_kg": 60.5, "reps": 7.6, "rpe": 8.5, "distance_meters": 30, "custom_metric": 1.5, "rep_range": {"start": 8, "end": 12}}`
		require.NoError(t, json.Unmarshal([]byte(data), &s))
		assert.Equal(t, 2, s.Index)
		assert.Equal(t, SetTypeWarmup, s.SetType)
		assert.Equal(t, 60.5, *s.WeightKg)
		assert.Equal(t, 8, *s.Reps)
		assert.Equal(t, 8.5, *s.RPE)
		assert.Equal(t, 30.0, *s.DistanceMeters)
		assert.Equal(t, 1.5, *s.CustomMetric)
		assert.Equal(t, 12.0, *s.RepRange.End)
	})

	t.Run("non-number is an error", func(t *testing.T) {
		var s Set
		assert.Error(t, json.Unmarshal([]byte(`{"reps": "eight"}`), &s))
	})
}

func TestWorkoutEventsDecode(t *testing.T) {
	const body = `{"page": 1, "page_count": 2, "events": [
		{"type": "updated", "workout": {"id": "w1", "title": "Push", "start_time": "2026-12-01T10:00:00Z", "end_time": "2026-12-01T11:00:00Z", "created_at": "2026-12-01T11:00:00Z", "updated_at": "2026-12-05T08:00:00Z", "exercises": []}},
		{"type": "deleted", "id": "w2", "deleted_at": "2026-12-04T09:30:00Z"}
	]}`

	var resp WorkoutEventsResponse
	require.NoError(t, json.Unmarshal([]byte(body), &resp))
	assert.Equal(t, 2, resp.PageCount)
	require.Len(t, resp.WorkoutEvents, 2)

	updated := resp.WorkoutEvents[0]
	assert.Equal(t, EventTypeUpdated, updated.Type)
	assert.Equal(t, "w1", updated.WorkoutID())
	assert.Equal(t, time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC), updated.Time())

	deleted := resp.WorkoutEvents[1]
	assert.Equal(t, EventTypeDeleted, deleted.Type)
	assert.Nil(t, deleted.Workout)
	assert.Equal(t, "w2", deleted.WorkoutID())
	assert.Equal(t, time.Date(2026, 12, 4, 9, 30, 0, 0, time.UTC), deleted.Time())

	assert.True(t, WorkoutEvent{Type: EventTypeDeleted}.Time().IsZero())
}

func TestWorkoutDecode_KeepsRoutineID(t *testing.T) {
	const body = `{"id": "w1", "title": "Pull", "routine_id": "r9",
		"start_time": "2026-12-01T10:00:00Z", "end_time": "2026-12-01T11:00:00Z",
		"created_at": "2026-12-01T11:00:00Z", "updated_at": "2026-12-01T11:00:00Z",
		"exercises": []}`

	var w Workout
	require.NoError(t, json.Unmarshal([]byte(body), &w))
	require.NotNil(t, w.RoutineID)
	assert.Equal(t, "r9", *w.RoutineID)

	out, err := json.Marshal(w)
	require.NoError(t, err)
	var printed map[string]any
	require.NoError(t, json.Unmarshal(out, &printed))
	assert.Equal(t, "r9", printed["routine_id"])
}

func TestWorkoutEventsDecode_RequiresEventsArray(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "empty array", body: `{"page": 1, "page_count": 0, "events": []}`},
		{name: "missing", body: `{"page": 1, "page_count": 1}`, wantErr: true},
		{name: "null", body: `{"page": 1, "page_count": 1, "events": null}`, wantErr: true},
		{name: "old key", body: `{"page": 1, "page_count": 1, "workout_events": []}`, wantErr: true},
		{name: "page_count missing", body: `{"page": 1, "events": []}`, wantErr: true},
		{name: "page null", body: `{"page": null, "page_count": 1, "events": []}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp WorkoutEventsResponse
			err := json.Unmarshal([]byte(tt.body), &resp)
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "workout events response has no")
				return
			}
			require.NoError(t, err)
			assert.Empty(t, resp.WorkoutEvents)
		})
	}
}

func TestListResponsesDecode_RequireListAndPaging(t *testing.T) {
	decoders := []struct {
		name   string
		key    string
		decode func(body string) error
	}{
		{"workouts", "workouts", func(b string) error { return json.Unmarshal([]byte(b), &WorkoutsResponse{}) }},
		{"routines", "routines", func(b string) error { return json.Unmarshal([]byte(b), &RoutinesResponse{}) }},
		{"routine_folders", "routine_folders", func(b string) error { return json.Unmarshal([]byte(b), &RoutineFoldersResponse{}) }},
		{"exercise_templates", "exercise_templates", func(b string) error { return json.Unmarshal([]byte(b), &ExerciseTemplatesResponse{}) }},
	}
	for _, d := range decoders {
		t.Run(d.name, func(t *testing.T) {
			tests := []struct {
				name    string
				body    string
				wantErr bool
			}{
				{name: "empty feed", body: `{"page": 1, "page_count": 0, "` + d.key + `": []}`},
				{name: "full", body: `{"page": 1, "page_count": 2, "` + d.key + `": []}`},
				{name: "empty object", body: `{}`, wantErr: true},
				{name: "list missing", body: `{"page": 1, "page_count": 1}`, wantErr: true},
				{name: "list null", body: `{"page": 1, "page_count": 1, "` + d.key + `": null}`, wantErr: true},
				{name: "page_count missing", body: `{"page": 1, "` + d.key + `": []}`, wantErr: true},
				{name: "page null", body: `{"page": null, "page_count": 1, "` + d.key + `": []}`, wantErr: true},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					err := d.decode(tt.body)
					if tt.wantErr {
						require.Error(t, err)
						assert.Contains(t, err.Error(), "response has no")
						return
					}
					require.NoError(t, err)
				})
			}
		})
	}
}
