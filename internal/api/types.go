package api

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

// Workout represents a workout session. As in Routine and RoutineFolder, a time
// the API did not send is zero, and omitzero leaves it out of JSON output.
type Workout struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	RoutineID   *string    `json:"routine_id,omitempty"`
	StartTime   time.Time  `json:"start_time,omitzero"`
	EndTime     time.Time  `json:"end_time,omitzero"`
	CreatedAt   time.Time  `json:"created_at,omitzero"`
	UpdatedAt   time.Time  `json:"updated_at,omitzero"`
	Exercises   []Exercise `json:"exercises"`
}

// Duration returns the workout duration
func (w *Workout) Duration() time.Duration {
	return w.EndTime.Sub(w.StartTime)
}

// ExerciseCount returns the number of exercises in the workout
func (w *Workout) ExerciseCount() int {
	return len(w.Exercises)
}

// TotalSets returns the total number of sets across all exercises
func (w *Workout) TotalSets() int {
	total := 0
	for _, e := range w.Exercises {
		total += len(e.Sets)
	}
	return total
}

// Exercise represents an exercise within a workout or routine.
type Exercise struct {
	Index              int    `json:"index"`
	Title              string `json:"title"`
	Notes              string `json:"notes,omitempty"`
	ExerciseTemplateID string `json:"exercise_template_id"`
	SupersetID         *int   `json:"superset_id,omitempty"`
	// RestSeconds is only returned for routine exercises. It must survive a
	// get-edit-update round trip, because routine updates replace the whole
	// routine.
	RestSeconds *int  `json:"rest_seconds,omitempty"`
	Sets        []Set `json:"sets"`
	// PinnedNotes are the separate notes, in order; Notes joins them into one
	// string. They are read from the API but not printed as JSON.
	PinnedNotes []ExerciseNote `json:"-"`
}

// ExerciseNote is one note on an exercise in a workout or routine
type ExerciseNote struct {
	Content string `json:"content"`
}

// UnmarshalJSON also reads pinned_notes, which the JSON output leaves out.
func (e *Exercise) UnmarshalJSON(data []byte) error {
	type plain Exercise // a defined type, so this UnmarshalJSON is not called again
	aux := struct {
		*plain
		PinnedNotes []ExerciseNote `json:"pinned_notes"`
	}{plain: (*plain)(e)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	e.PinnedNotes = aux.PinnedNotes
	return nil
}

// Set represents a single set of an exercise
type Set struct {
	Index           int      `json:"index"`
	SetType         SetType  `json:"type"`
	WeightKg        *float64 `json:"weight_kg,omitempty"`
	Reps            *int     `json:"reps,omitempty"`
	DistanceMeters  *float64 `json:"distance_meters,omitempty"`
	DurationSeconds *int     `json:"duration_seconds,omitempty"`
	CustomMetric    *float64 `json:"custom_metric,omitempty"`
	// RepRange is only returned for routine sets.
	RepRange *RepRange `json:"rep_range,omitempty"`
	RPE      *float64  `json:"rpe,omitempty"`
}

// UnmarshalJSON rounds a decimal reps or duration_seconds to the nearest whole
// number. The API spec declares both as numbers, so a value such as 45.5 is
// valid, but the CLI and the update requests use whole numbers.
func (s *Set) UnmarshalJSON(data []byte) error {
	type plain Set // a defined type, so this UnmarshalJSON is not called again
	aux := struct {
		*plain
		Reps            *float64 `json:"reps"`
		DurationSeconds *float64 `json:"duration_seconds"`
	}{plain: (*plain)(s)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	s.Reps = roundToInt(aux.Reps)
	s.DurationSeconds = roundToInt(aux.DurationSeconds)
	return nil
}

// roundToInt rounds *f half away from zero, or returns nil for nil.
func roundToInt(f *float64) *int {
	if f == nil {
		return nil
	}
	n := int(math.Round(*f))
	return &n
}

// SetType represents the type of set
type SetType string

const (
	SetTypeNormal  SetType = "normal"
	SetTypeWarmup  SetType = "warmup"
	SetTypeDropset SetType = "dropset"
	SetTypeFailure SetType = "failure"
)

// Routine represents a workout routine template
type Routine struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	FolderID  *int       `json:"folder_id,omitempty"`
	CreatedAt time.Time  `json:"created_at,omitzero"`
	UpdatedAt time.Time  `json:"updated_at,omitzero"`
	Exercises []Exercise `json:"exercises"`
}

// RoutineFolder represents a folder for organizing routines
type RoutineFolder struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Index     int       `json:"index"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// ExerciseTemplate represents an exercise definition from the Hevy database
type ExerciseTemplate struct {
	ID                    string   `json:"id"`
	Title                 string   `json:"title"`
	Type                  string   `json:"type,omitempty"`
	PrimaryMuscleGroup    string   `json:"primary_muscle_group"`
	SecondaryMuscleGroups []string `json:"secondary_muscle_groups,omitempty"`
	Equipment             string   `json:"equipment,omitempty"`
	IsCustom              bool     `json:"is_custom"`
}

// WorkoutEvent is one entry of GET /workouts/events. An "updated" event
// carries the full workout; a "deleted" event carries only the workout ID and
// the deletion time.
type WorkoutEvent struct {
	Type      EventType  `json:"type"`
	Workout   *Workout   `json:"workout,omitempty"`
	ID        string     `json:"id,omitempty"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// WorkoutID returns the ID of the workout the event refers to.
func (e WorkoutEvent) WorkoutID() string {
	if e.Workout != nil {
		return e.Workout.ID
	}
	return e.ID
}

// Time returns when the change happened: the workout's update time for an
// updated event, or the deletion time for a deleted event. It returns the
// zero time when the event carries neither.
func (e WorkoutEvent) Time() time.Time {
	if e.Workout != nil {
		return e.Workout.UpdatedAt
	}
	if e.DeletedAt != nil {
		return *e.DeletedAt
	}
	return time.Time{}
}

// EventType represents the type of workout event
type EventType string

const (
	EventTypeUpdated EventType = "updated"
	EventTypeDeleted EventType = "deleted"
)

// API Response types

// WorkoutsResponse represents the /workouts endpoint response
type WorkoutsResponse struct {
	Page      int       `json:"page"`
	PageCount int       `json:"page_count"`
	Workouts  []Workout `json:"workouts"`
}

// UnmarshalJSON requires the "workouts" array and the paging fields, so a response
// that dropped or renamed one cannot pass for an empty or one-page feed.
// (Explicit "page_count": 0 is valid: the API reports it for an empty feed.)
func (r *WorkoutsResponse) UnmarshalJSON(data []byte) error {
	type plain WorkoutsResponse
	var check struct {
		List      json.RawMessage `json:"workouts"`
		Page      json.RawMessage `json:"page"`
		PageCount json.RawMessage `json:"page_count"`
	}
	if err := json.Unmarshal(data, &check); err != nil {
		return err
	}
	if missing(check.List) || missing(check.Page) || missing(check.PageCount) {
		return errors.New(`workouts response has no "workouts", "page" or "page_count"`)
	}
	return json.Unmarshal(data, (*plain)(r))
}

// WorkoutCountResponse represents the /workouts/count endpoint response.
// WorkoutCount is nil when the response has no count, which is not a count of 0.
type WorkoutCountResponse struct {
	WorkoutCount *int `json:"workout_count"`
}

// RoutinesResponse represents the /routines endpoint response
type RoutinesResponse struct {
	Page      int       `json:"page"`
	PageCount int       `json:"page_count"`
	Routines  []Routine `json:"routines"`
}

// UnmarshalJSON requires the "routines" array and the paging fields, so a response
// that dropped or renamed one cannot pass for an empty or one-page feed.
// (Explicit "page_count": 0 is valid: the API reports it for an empty feed.)
func (r *RoutinesResponse) UnmarshalJSON(data []byte) error {
	type plain RoutinesResponse
	var check struct {
		List      json.RawMessage `json:"routines"`
		Page      json.RawMessage `json:"page"`
		PageCount json.RawMessage `json:"page_count"`
	}
	if err := json.Unmarshal(data, &check); err != nil {
		return err
	}
	if missing(check.List) || missing(check.Page) || missing(check.PageCount) {
		return errors.New(`routines response has no "routines", "page" or "page_count"`)
	}
	return json.Unmarshal(data, (*plain)(r))
}

// RoutineFoldersResponse represents the /routine_folders endpoint response
type RoutineFoldersResponse struct {
	Page           int             `json:"page"`
	PageCount      int             `json:"page_count"`
	RoutineFolders []RoutineFolder `json:"routine_folders"`
}

// UnmarshalJSON requires the "routine_folders" array and the paging fields, so a response
// that dropped or renamed one cannot pass for an empty or one-page feed.
// (Explicit "page_count": 0 is valid: the API reports it for an empty feed.)
func (r *RoutineFoldersResponse) UnmarshalJSON(data []byte) error {
	type plain RoutineFoldersResponse
	var check struct {
		List      json.RawMessage `json:"routine_folders"`
		Page      json.RawMessage `json:"page"`
		PageCount json.RawMessage `json:"page_count"`
	}
	if err := json.Unmarshal(data, &check); err != nil {
		return err
	}
	if missing(check.List) || missing(check.Page) || missing(check.PageCount) {
		return errors.New(`routine folders response has no "routine_folders", "page" or "page_count"`)
	}
	return json.Unmarshal(data, (*plain)(r))
}

// ExerciseTemplatesResponse represents the /exercise_templates endpoint response
type ExerciseTemplatesResponse struct {
	Page              int                `json:"page"`
	PageCount         int                `json:"page_count"`
	ExerciseTemplates []ExerciseTemplate `json:"exercise_templates"`
}

// UnmarshalJSON requires the "exercise_templates" array and the paging fields, so a response
// that dropped or renamed one cannot pass for an empty or one-page feed.
// (Explicit "page_count": 0 is valid: the API reports it for an empty feed.)
func (r *ExerciseTemplatesResponse) UnmarshalJSON(data []byte) error {
	type plain ExerciseTemplatesResponse
	var check struct {
		List      json.RawMessage `json:"exercise_templates"`
		Page      json.RawMessage `json:"page"`
		PageCount json.RawMessage `json:"page_count"`
	}
	if err := json.Unmarshal(data, &check); err != nil {
		return err
	}
	if missing(check.List) || missing(check.Page) || missing(check.PageCount) {
		return errors.New(`exercise templates response has no "exercise_templates", "page" or "page_count"`)
	}
	return json.Unmarshal(data, (*plain)(r))
}

// WorkoutEventsResponse represents the /workouts/events endpoint response
type WorkoutEventsResponse struct {
	Page          int            `json:"page"`
	PageCount     int            `json:"page_count"`
	WorkoutEvents []WorkoutEvent `json:"events"`
}

// UnmarshalJSON requires the "events" array and the paging fields. Without the
// check, a response that renamed or dropped a field would decode as an empty
// or one-page feed, which is how an earlier key mismatch went unnoticed.
// (Explicit "page_count": 0 is valid: the API reports it for an empty feed.)
func (r *WorkoutEventsResponse) UnmarshalJSON(data []byte) error {
	type plain WorkoutEventsResponse
	var check struct {
		Events    json.RawMessage `json:"events"`
		Page      json.RawMessage `json:"page"`
		PageCount json.RawMessage `json:"page_count"`
	}
	if err := json.Unmarshal(data, &check); err != nil {
		return err
	}
	if missing(check.Events) {
		return errors.New(`workout events response has no "events" array`)
	}
	if missing(check.Page) || missing(check.PageCount) {
		return errors.New(`workout events response has no "page" or "page_count"`)
	}
	return json.Unmarshal(data, (*plain)(r))
}

// missing reports whether a JSON field was absent or null.
func missing(field json.RawMessage) bool {
	return len(field) == 0 || string(field) == "null"
}

// ---- Request types for POST/PUT operations ----

// CreateWorkoutRequest represents the request body for POST /workouts
type CreateWorkoutRequest struct {
	Workout CreateWorkoutData `json:"workout"`
}

// CreateWorkoutData represents the workout data for creation
type CreateWorkoutData struct {
	Title       string                  `json:"title"`
	Description *string                 `json:"description,omitempty"`
	StartTime   string                  `json:"start_time"`
	EndTime     string                  `json:"end_time"`
	IsPrivate   bool                    `json:"is_private,omitempty"`
	Exercises   []CreateWorkoutExercise `json:"exercises"`
}

// CreateWorkoutExercise represents an exercise in a workout creation request
type CreateWorkoutExercise struct {
	ExerciseTemplateID string  `json:"exercise_template_id"`
	SupersetID         *int    `json:"superset_id,omitempty"`
	Notes              *string `json:"notes,omitempty"`
	// PinnedNotes replaces all of the exercise's notes, and the API then ignores
	// Notes. An empty list removes the notes, so it is sent; only nil is left out.
	PinnedNotes []ExerciseNoteInput `json:"pinned_notes,omitzero"`
	Sets        []CreateWorkoutSet  `json:"sets"`
}

// ExerciseNoteInput represents one note on an exercise in a create or update
// request for a workout or routine
type ExerciseNoteInput struct {
	Content string `json:"content"`
}

// CreateWorkoutSet represents a set in a workout creation request
type CreateWorkoutSet struct {
	Type            SetType  `json:"type"`
	WeightKg        *float64 `json:"weight_kg,omitempty"`
	Reps            *int     `json:"reps,omitempty"`
	DistanceMeters  *int     `json:"distance_meters,omitempty"`
	DurationSeconds *int     `json:"duration_seconds,omitempty"`
	CustomMetric    *float64 `json:"custom_metric,omitempty"`
	RPE             *float64 `json:"rpe,omitempty"`
}

// UpdateWorkoutRequest represents the request body for PUT /workouts/{id}
type UpdateWorkoutRequest struct {
	Workout UpdateWorkoutData `json:"workout"`
}

// UpdateWorkoutData represents the workout data for update
type UpdateWorkoutData struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	// IsPrivate must be set on every update: the API treats an omitted
	// value as false and makes the workout public. GET does not return it.
	IsPrivate *bool                   `json:"is_private,omitempty"`
	Exercises []CreateWorkoutExercise `json:"exercises"`
}

// CreateRoutineRequest represents the request body for POST /routines
type CreateRoutineRequest struct {
	Routine CreateRoutineData `json:"routine"`
}

// CreateRoutineData represents the routine data for creation. FolderID is
// always sent: null puts the routine in the default "My Routines" folder, and
// the API rejects a request that leaves the key out ("Invalid routine folder
// id: undefined").
type CreateRoutineData struct {
	Title     string                  `json:"title"`
	FolderID  *int                    `json:"folder_id"`
	Notes     *string                 `json:"notes,omitempty"`
	Exercises []CreateRoutineExercise `json:"exercises"`
}

// CreateRoutineExercise represents an exercise in a routine creation request
type CreateRoutineExercise struct {
	ExerciseTemplateID string  `json:"exercise_template_id"`
	SupersetID         *int    `json:"superset_id,omitempty"`
	RestSeconds        *int    `json:"rest_seconds,omitempty"`
	Notes              *string `json:"notes,omitempty"`
	// PinnedNotes replaces all of the exercise's notes, and the API then ignores
	// Notes. An empty list removes the notes, so it is sent; only nil is left out.
	PinnedNotes []ExerciseNoteInput `json:"pinned_notes,omitzero"`
	Sets        []CreateRoutineSet  `json:"sets"`
}

// CreateRoutineSet represents a set in a routine creation request
type CreateRoutineSet struct {
	Type            SetType   `json:"type"`
	WeightKg        *float64  `json:"weight_kg,omitempty"`
	Reps            *int      `json:"reps,omitempty"`
	DistanceMeters  *int      `json:"distance_meters,omitempty"`
	DurationSeconds *int      `json:"duration_seconds,omitempty"`
	CustomMetric    *float64  `json:"custom_metric,omitempty"`
	RepRange        *RepRange `json:"rep_range,omitempty"`
}

// RepRange represents a range of reps for a set
type RepRange struct {
	Start *float64 `json:"start,omitempty"`
	End   *float64 `json:"end,omitempty"`
}

// UpdateRoutineRequest represents the request body for PUT /routines/{id}
type UpdateRoutineRequest struct {
	Routine UpdateRoutineData `json:"routine"`
}

// UpdateRoutineData represents the routine data for update
type UpdateRoutineData struct {
	Title     string                  `json:"title"`
	FolderID  *int                    `json:"folder_id,omitempty"`
	Notes     *string                 `json:"notes,omitempty"`
	Exercises []CreateRoutineExercise `json:"exercises"`
}

// CreateRoutineFolderRequest represents the request body for POST /routine_folders
type CreateRoutineFolderRequest struct {
	RoutineFolder CreateRoutineFolderData `json:"routine_folder"`
}

// CreateRoutineFolderData represents the folder data for creation
type CreateRoutineFolderData struct {
	Title string `json:"title"`
}

// WorkoutResponse represents the response from POST/PUT /workouts
type WorkoutResponse struct {
	Workout Workout `json:"workout"`
}

// UnmarshalJSON accepts every shape the write endpoints are documented or
// observed to return: {"workout": {...}}, {"workout": [{...}]} (the spec for
// POST) and a bare workout object (the spec for PUT). A response without a
// workout ID is an error, so an empty record cannot pass for a successful write.
func (r *WorkoutResponse) UnmarshalJSON(data []byte) error {
	var wrapper struct {
		Workout json.RawMessage `json:"workout"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}
	raw := wrapper.Workout
	if missing(raw) {
		raw = data // bare workout
	}
	var w Workout
	if err := decodeOne(raw, &w); err != nil {
		return fmt.Errorf("workout response %w", err)
	}
	if w.ID == "" {
		return errors.New(`workout response has no "workout" or "id"`)
	}
	r.Workout = w
	return nil
}

// RoutineResponse represents the response from POST/PUT /routines.
// The API wraps the routine in an array ({"routine": [ {...} ]}); a single
// object is accepted too.
type RoutineResponse struct {
	Routine Routine `json:"routine"`
}

// UnmarshalJSON accepts {"routine": {...}} (the spec) and {"routine": [{...}]}
// (what the API returns for create and update; see obay/hevycli#2 and #6). A
// response without a routine ID is an error, so an empty record cannot pass for
// a successful write.
func (r *RoutineResponse) UnmarshalJSON(data []byte) error {
	var wrapper struct {
		Routine json.RawMessage `json:"routine"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}
	if missing(wrapper.Routine) {
		return errors.New(`routine response has no "routine"`)
	}
	var rt Routine
	if err := decodeOne(wrapper.Routine, &rt); err != nil {
		return fmt.Errorf("routine response %w", err)
	}
	if rt.ID == "" {
		return errors.New(`routine response has no "id"`)
	}
	r.Routine = rt
	return nil
}

// decodeOne decodes raw into v. raw is either a JSON object or an array
// holding exactly one object; write endpoints have returned both shapes.
// Errors read as a continuation of "<type> response", for example
// "has 2 items, want 1".
func decodeOne(raw json.RawMessage, v any) error {
	trimmed := bytes.TrimLeft(raw, " \t\r\n")
	if len(trimmed) == 0 || trimmed[0] != '[' {
		if err := json.Unmarshal(raw, v); err != nil {
			return fmt.Errorf("decode: %w", err)
		}
		return nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	if len(items) != 1 {
		return fmt.Errorf("has %d items, want 1", len(items))
	}
	if err := json.Unmarshal(items[0], v); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

// RoutineFolderResponse represents the response from POST /routine_folders
type RoutineFolderResponse struct {
	RoutineFolder RoutineFolder `json:"routine_folder"`
}

// UnmarshalJSON accepts a bare folder (the spec) and {"routine_folder": {...}}.
// CreateRoutineFolder rejects a folder without an ID.
func (r *RoutineFolderResponse) UnmarshalJSON(data []byte) error {
	var wrapper struct {
		RoutineFolder json.RawMessage `json:"routine_folder"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}
	raw := wrapper.RoutineFolder
	if missing(raw) {
		raw = data // bare folder
	}
	return json.Unmarshal(raw, &r.RoutineFolder)
}

// ---- Custom Exercise Types ----

// ExerciseType represents the type of exercise tracking
type ExerciseType string

const (
	ExerciseTypeWeightReps          ExerciseType = "weight_reps"
	ExerciseTypeRepsOnly            ExerciseType = "reps_only"
	ExerciseTypeBodyweightReps      ExerciseType = "bodyweight_reps"
	ExerciseTypeBodyweightAssisted  ExerciseType = "bodyweight_assisted_reps"
	ExerciseTypeDuration            ExerciseType = "duration"
	ExerciseTypeWeightDuration      ExerciseType = "weight_duration"
	ExerciseTypeDistanceDuration    ExerciseType = "distance_duration"
	ExerciseTypeShortDistanceWeight ExerciseType = "short_distance_weight"
)

// MuscleGroup represents muscle groups for exercises
type MuscleGroup string

const (
	MuscleGroupAbdominals MuscleGroup = "abdominals"
	MuscleGroupShoulders  MuscleGroup = "shoulders"
	MuscleGroupBiceps     MuscleGroup = "biceps"
	MuscleGroupTriceps    MuscleGroup = "triceps"
	MuscleGroupForearms   MuscleGroup = "forearms"
	MuscleGroupQuadriceps MuscleGroup = "quadriceps"
	MuscleGroupHamstrings MuscleGroup = "hamstrings"
	MuscleGroupCalves     MuscleGroup = "calves"
	MuscleGroupGlutes     MuscleGroup = "glutes"
	MuscleGroupAbductors  MuscleGroup = "abductors"
	MuscleGroupAdductors  MuscleGroup = "adductors"
	MuscleGroupLats       MuscleGroup = "lats"
	MuscleGroupUpperBack  MuscleGroup = "upper_back"
	MuscleGroupTraps      MuscleGroup = "traps"
	MuscleGroupLowerBack  MuscleGroup = "lower_back"
	MuscleGroupChest      MuscleGroup = "chest"
	MuscleGroupCardio     MuscleGroup = "cardio"
	MuscleGroupNeck       MuscleGroup = "neck"
	MuscleGroupFullBody   MuscleGroup = "full_body"
	MuscleGroupOther      MuscleGroup = "other"
)

// EquipmentCategory represents equipment types
type EquipmentCategory string

const (
	EquipmentNone           EquipmentCategory = "none"
	EquipmentBarbell        EquipmentCategory = "barbell"
	EquipmentDumbbell       EquipmentCategory = "dumbbell"
	EquipmentKettlebell     EquipmentCategory = "kettlebell"
	EquipmentMachine        EquipmentCategory = "machine"
	EquipmentPlate          EquipmentCategory = "plate"
	EquipmentResistanceBand EquipmentCategory = "resistance_band"
	EquipmentSuspension     EquipmentCategory = "suspension"
	EquipmentOther          EquipmentCategory = "other"
)

// CreateCustomExerciseRequest represents the request body for POST /exercise_templates
type CreateCustomExerciseRequest struct {
	Exercise CreateCustomExerciseData `json:"exercise"`
}

// CreateCustomExerciseData represents the custom exercise data for creation
type CreateCustomExerciseData struct {
	Title             string            `json:"title"`
	ExerciseType      ExerciseType      `json:"exercise_type"`
	EquipmentCategory EquipmentCategory `json:"equipment_category"`
	MuscleGroup       MuscleGroup       `json:"muscle_group"`
	OtherMuscles      []MuscleGroup     `json:"other_muscles,omitempty"`
}

// fillFrom sets every field that t lacks to what the create request asked for.
func (t *ExerciseTemplate) fillFrom(req CreateCustomExerciseData) {
	t.Title = cmp.Or(t.Title, req.Title)
	t.Type = cmp.Or(t.Type, string(req.ExerciseType))
	t.PrimaryMuscleGroup = cmp.Or(t.PrimaryMuscleGroup, string(req.MuscleGroup))
	t.Equipment = cmp.Or(t.Equipment, string(req.EquipmentCategory))
	if t.SecondaryMuscleGroups == nil {
		for _, muscle := range req.OtherMuscles {
			t.SecondaryMuscleGroups = append(t.SecondaryMuscleGroups, string(muscle))
		}
	}
	t.IsCustom = true // the endpoint creates nothing else
}

// ExerciseTemplateResponse represents the response from POST /exercise_templates
type ExerciseTemplateResponse struct {
	ExerciseTemplate ExerciseTemplate `json:"exercise_template"`
}

// UnmarshalJSON accepts {"id": <integer>} (the spec), a bare template and
// {"exercise_template": {...}}. The ID may be a number or a string.
// CreateCustomExercise rejects a template without an ID.
func (r *ExerciseTemplateResponse) UnmarshalJSON(data []byte) error {
	var wrapper struct {
		ExerciseTemplate json.RawMessage `json:"exercise_template"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}
	raw := wrapper.ExerciseTemplate
	if missing(raw) {
		raw = data // bare template, or only its ID
	}
	type plain ExerciseTemplate
	var template struct {
		plain
		ID json.RawMessage `json:"id"` // takes precedence over plain.ID
	}
	if err := json.Unmarshal(raw, &template); err != nil {
		return err
	}
	r.ExerciseTemplate = ExerciseTemplate(template.plain)
	if missing(template.ID) {
		return nil
	}
	if template.ID[0] == '"' {
		return json.Unmarshal(template.ID, &r.ExerciseTemplate.ID)
	}
	var id json.Number
	if err := json.Unmarshal(template.ID, &id); err != nil {
		return err
	}
	r.ExerciseTemplate.ID = id.String()
	return nil
}
