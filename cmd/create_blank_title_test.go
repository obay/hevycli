package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// inputFile writes content to a JSON file and returns its path.
func inputFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

// assertTitleRefused runs a create or update command and checks that it fails with
// wantErr and sends nothing to the API.
func assertTitleRefused(t *testing.T, wantErr string, args ...string) {
	t.Helper()
	server := newFakeAPI(t, respond(http.StatusCreated, `{}`))

	res := newCLI(t, server.URL).run(args...)

	assert.Equal(t, api.ExitGeneralError, res.exitCode, "stdout: %s", res.stdout)
	assert.Contains(t, res.stderr, wantErr)
	assert.Empty(t, server.requestKeys(), "a request was sent")
}

// sentTitle runs a create or update command and returns the title it sends inside the
// JSON object named record.
func sentTitle(t *testing.T, record string, args ...string) string {
	t.Helper()
	bodies := make(chan []byte, 1)
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- body
		// The reply does not matter here, only what was sent.
		w.WriteHeader(http.StatusBadRequest)
	})

	res := newCLI(t, server.URL).run(args...)

	require.Len(t, bodies, 1, "want one request; stderr: %s", res.stderr)
	var sent map[string]struct {
		Title string `json:"title"`
	}
	require.NoError(t, json.Unmarshal(<-bodies, &sent))
	require.Contains(t, sent, record)
	return sent[record].Title
}

func TestFolderCreateRefusesBlankTitle(t *testing.T) {
	for _, title := range []string{"", "   ", "\t\n"} {
		assertTitleRefused(t, "folder title cannot be empty", "folder", "create", title)
	}
}

func TestFolderCreateTrimsTitle(t *testing.T) {
	assert.Equal(t, "Push Pull", sentTitle(t, "routine_folder", "folder", "create", "  Push Pull "))
}

func TestExerciseCreateRefusesBlankTitle(t *testing.T) {
	const wantErr = "exercise title cannot be empty"
	named := inputFile(t, `{"exercise":{"title":"Cable Fly","exercise_type":"weight_reps","muscle_group":"chest","equipment_category":"machine"}}`)
	blank := inputFile(t, `{"exercise":{"title":"   ","exercise_type":"weight_reps","muscle_group":"chest","equipment_category":"machine"}}`)
	missing := inputFile(t, `{"exercise":{"exercise_type":"weight_reps","muscle_group":"chest","equipment_category":"machine"}}`)

	t.Run("flag", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "exercise", "create", "--title", "   ", "--muscle", "chest")
	})
	t.Run("file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "exercise", "create", "--file", blank)
	})
	t.Run("file without a title", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "exercise", "create", "--file", missing)
	})
	t.Run("flag over file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "exercise", "create", "--file", named, "--title", "   ")
	})
}

func TestExerciseCreateTrimsTitle(t *testing.T) {
	file := inputFile(t, `{"exercise":{"title":" Cable Fly  ","exercise_type":"weight_reps","muscle_group":"chest","equipment_category":"machine"}}`)

	assert.Equal(t, "Cable Fly", sentTitle(t, "exercise", "exercise", "create", "--file", file))
	assert.Equal(t, "Plank", sentTitle(t, "exercise", "exercise", "create", "--title", " Plank ", "--muscle", "abdominals"))
}

func TestRoutineCreateRefusesBlankTitle(t *testing.T) {
	const wantErr = "routine title cannot be empty"
	named := inputFile(t, `{"routine":{"title":"Push Day","folder_id":null,"exercises":[]}}`)
	blank := inputFile(t, `{"routine":{"title":"   ","folder_id":null,"exercises":[]}}`)
	missing := inputFile(t, `{"routine":{"folder_id":null,"exercises":[]}}`)

	t.Run("file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "routine", "create", "--file", blank)
	})
	t.Run("file without a title", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "routine", "create", "--file", missing)
	})
	t.Run("flag over file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "routine", "create", "--file", named, "--title", "   ")
	})
}

func TestRoutineCreateTrimsTitle(t *testing.T) {
	file := inputFile(t, `{"routine":{"title":" Push Day  ","folder_id":null,"exercises":[]}}`)

	assert.Equal(t, "Push Day", sentTitle(t, "routine", "routine", "create", "--file", file))
	assert.Equal(t, "Pull Day", sentTitle(t, "routine", "routine", "create", "--file", file, "--title", " Pull Day "))
}

func TestWorkoutCreateRefusesBlankTitle(t *testing.T) {
	const wantErr = "workout title cannot be empty"
	named := inputFile(t, `{"workout":{"title":"Leg Day","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","exercises":[]}}`)
	blank := inputFile(t, `{"workout":{"title":"   ","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","exercises":[]}}`)
	missing := inputFile(t, `{"workout":{"start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","exercises":[]}}`)

	t.Run("file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "workout", "create", "--file", blank)
	})
	t.Run("file without a title", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "workout", "create", "--file", missing)
	})
	t.Run("flag over file", func(t *testing.T) {
		assertTitleRefused(t, wantErr, "workout", "create", "--file", named, "--title", "   ")
	})
}

func TestWorkoutCreateTrimsTitle(t *testing.T) {
	file := inputFile(t, `{"workout":{"title":" Leg Day  ","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z","exercises":[]}}`)

	assert.Equal(t, "Leg Day", sentTitle(t, "workout", "workout", "create", "--file", file))
	assert.Equal(t, "Arm Day", sentTitle(t, "workout", "workout", "create", "--file", file, "--title", " Arm Day "))
}
