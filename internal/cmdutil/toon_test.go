package cmdutil

import (
	"testing"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/toon"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The end mark finds a cut after any byte: only the final line break can be missing.
func TestParseRecordRefusesTOONCutAnywhere(t *testing.T) {
	ReadTOON = true
	t.Cleanup(func() { ReadTOON = false })

	const (
		fields = `"title":"Old","exercises":[{"exercise_template_id":"D04AC939","notes":"Slow\nThen: \"fast\" 💪","sets":[]},` +
			`{"exercise_template_id":"79D0BB3A","superset_id":0,"sets":[`
		table = fields + `{"type":"warmup","reps":10},{"type":"normal","reps":8}]}]}`
		list  = fields + `{"type":"warmup"},{"type":"normal","weight_kg":60,"rep_range":{"start":8,"end":12}}]}]}`
		times = `{"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","is_private":true,`
	)
	tests := []struct{ kind, name, record string }{
		{"routine", "table", `{"folder_id":42,` + table},
		{"routine", "list", `{"folder_id":42,` + list},
		{"workout", "table", times + table},
		{"workout", "list", times + list},
		{"exercise", "fields", `{"title":"Old","exercise_type":"duration","muscle_group":"chest","other_muscles":["triceps","neck"]}`},
	}
	parse := map[string][]func([]byte) error{
		"routine": {
			func(data []byte) error {
				var req api.CreateRoutineRequest
				return ParseRecord("routine", data, &req, &req.Routine)
			},
			func(data []byte) error {
				var req api.UpdateRoutineRequest
				return ParseRecord("routine", data, &req, &req.Routine)
			},
		},
		"workout": {
			func(data []byte) error {
				var req api.CreateWorkoutRequest
				return ParseRecord("workout", data, &req, &req.Workout)
			},
			func(data []byte) error {
				var req api.UpdateWorkoutRequest
				return ParseRecord("workout", data, &req, &req.Workout)
			},
		},
		"exercise": {
			func(data []byte) error {
				var req api.CreateCustomExerciseRequest
				return ParseRecord("exercise", data, &req, &req.Exercise)
			},
		},
	}
	for _, tt := range tests {
		files := map[string]string{"wrapped": `{"` + tt.kind + `":` + tt.record + `}`}
		if tt.kind != "exercise" {
			files["alone"] = tt.record
		}
		for name, content := range files {
			t.Run(tt.kind+"/"+tt.name+"/"+name, func(t *testing.T) {
				text, err := toon.FromJSON([]byte(content))
				require.NoError(t, err)
				whole := string(text) + "\nend_of: " + tt.kind + "\n"

				for _, parse := range parse[tt.kind] {
					assert.NoError(t, parse([]byte(whole)))
					assert.NoError(t, parse([]byte(whole[:len(whole)-1])))
					for end := range len(whole) - 1 {
						assert.Error(t, parse([]byte(whole[:end])), "%s", whole[:end])
					}
				}
			})
		}
	}
}
