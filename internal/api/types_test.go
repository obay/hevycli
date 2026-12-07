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

// routineAPIJSON mirrors a GET /routines/{id} response body, including the
// fields an update must carry back: rest_seconds, custom_metric, rep_range
// and a whole-number distance_meters (the request types take whole meters).
const routineAPIJSON = `{"routine": {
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
}}`

func TestRoutineDecode_KeepsUpdateFields(t *testing.T) {
	var resp RoutineResponse
	require.NoError(t, json.Unmarshal([]byte(routineAPIJSON), &resp))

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
	var resp RoutineResponse
	require.NoError(t, json.Unmarshal([]byte(routineAPIJSON), &resp))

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
