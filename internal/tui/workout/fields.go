package workout

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/obay/hevycli/internal/api"
)

// The API's exercise_templates also return these types, which it does not accept
// for a custom exercise.
const (
	exerciseTypeFloorsDuration api.ExerciseType = "floors_duration"
	exerciseTypeStepsDuration  api.ExerciseType = "steps_duration"
)

// setField is one measurement of a set, such as its weight or its duration.
type setField struct {
	label string // names the field in the table and in errors
	hint  string // how to enter it, shown next to the label
	unit  string // follows the value in the table
	limit int    // most characters that can be entered
	// get returns the value as it is entered, or "" when the set has none.
	get func(SetData) string
	// set stores an entered value; "" clears it. On an error the set is unchanged.
	set func(*SetData, string) error
}

var (
	weightField = setField{
		label: "Weight", hint: "kg", unit: " kg", limit: 6,
		get: func(s SetData) string { return formatDecimal(s.Weight) },
		set: func(s *SetData, v string) error { return store(&s.Weight, v, parseDecimal) },
	}
	repsField = setField{
		label: "Reps", limit: 4,
		get: func(s SetData) string { return formatWhole(s.Reps) },
		set: func(s *SetData, v string) error { return store(&s.Reps, v, parseWhole) },
	}
	distanceField = setField{
		label: "Distance", hint: "m", unit: " m", limit: 6,
		get: func(s SetData) string { return formatWhole(s.DistanceMeters) },
		set: func(s *SetData, v string) error { return store(&s.DistanceMeters, v, parseWhole) },
	}
	timeField = setField{
		label: "Time", hint: "m:ss or seconds", limit: 8,
		get: func(s SetData) string { return formatSeconds(s.DurationSeconds) },
		set: func(s *SetData, v string) error { return store(&s.DurationSeconds, v, parseSeconds) },
	}
	floorsField = customField("Floors")
	stepsField  = customField("Steps")
)

// customField is a count that the API keeps in custom_metric.
func customField(label string) setField {
	return setField{
		label: label, limit: 6,
		get: func(s SetData) string { return formatDecimal(s.CustomMetric) },
		set: func(s *SetData, v string) error { return store(&s.CustomMetric, v, parseDecimal) },
	}
}

// fieldsFor returns the fields to log for an exercise type, in order. Every type
// that measures no time or distance, and an unknown type, gets weight and reps.
func fieldsFor(exerciseType string) []setField {
	switch api.ExerciseType(exerciseType) {
	case api.ExerciseTypeDuration:
		return []setField{timeField}
	case api.ExerciseTypeWeightDuration:
		return []setField{weightField, timeField}
	case api.ExerciseTypeDistanceDuration:
		return []setField{distanceField, timeField}
	case api.ExerciseTypeShortDistanceWeight:
		return []setField{weightField, distanceField}
	case exerciseTypeFloorsDuration:
		return []setField{floorsField, timeField}
	case exerciseTypeStepsDuration:
		return []setField{stepsField, timeField}
	default:
		return []setField{weightField, repsField}
	}
}

// store parses v into *dst, or sets it to nil when v is blank.
func store[T any](dst **T, v string, parse func(string) (T, error)) error {
	v = strings.TrimSpace(v)
	if v == "" {
		*dst = nil
		return nil
	}
	parsed, err := parse(v)
	if err != nil {
		return err
	}
	*dst = &parsed
	return nil
}

var (
	decimalPattern = regexp.MustCompile(`^(\d+\.?\d*|\.\d+)$`)
	wholePattern   = regexp.MustCompile(`^\d+$`)
	timePattern    = regexp.MustCompile(`^(\d+|\d+:[0-5]?\d):[0-5]\d$`)
)

func parseDecimal(v string) (float64, error) {
	if !decimalPattern.MatchString(v) {
		return 0, errors.New("enter a number such as 60 or 62.5")
	}
	return strconv.ParseFloat(v, 64)
}

func parseWhole(v string) (int, error) {
	if !wholePattern.MatchString(v) {
		return 0, errors.New("enter a whole number")
	}
	return strconv.Atoi(v)
}

// parseSeconds reads h:mm:ss, m:ss or a number of seconds.
func parseSeconds(v string) (int, error) {
	if wholePattern.MatchString(v) {
		return strconv.Atoi(v)
	}
	if !timePattern.MatchString(v) {
		return 0, errors.New("enter a time such as 1:30 or 1:02:03, or seconds such as 90")
	}
	total := 0
	for _, part := range strings.Split(v, ":") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0, err
		}
		total = total*60 + n
	}
	return total, nil
}

func formatDecimal(f *float64) string {
	if f == nil {
		return ""
	}
	return strconv.FormatFloat(*f, 'f', -1, 64)
}

func formatWhole(n *int) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(*n)
}

func formatSeconds(n *int) string {
	if n == nil {
		return ""
	}
	h, m, s := *n/3600, *n/60%60, *n%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
