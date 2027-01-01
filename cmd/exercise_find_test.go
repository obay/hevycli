package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// templatePages returns a handler that answers GET /exercise_templates with these pages.
// A template is written as its title, with a * before it when it is custom. Its ID is its
// title too.
func templatePages(t *testing.T, requested *[]string, pages ...[]string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		*requested = append(*requested, page)
		var number int
		_, err := fmt.Sscan(page, &number)
		if err != nil || number < 1 || number > len(pages) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		templates := []map[string]any{}
		for _, title := range pages[number-1] {
			name, custom := strings.CutPrefix(title, "*")
			templates = append(templates, map[string]any{"id": name, "title": name, "primary_muscle_group": "chest",
				"equipment": "barbell", "is_custom": custom})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"page": number, "page_count": len(pages), "exercise_templates": templates})
	}
}

// findExercises runs hevycli with args and -o json, and returns the titles it prints and
// the pages it requested.
func findExercises(t *testing.T, pages [][]string, args ...string) (titles, requested []string) {
	t.Helper()
	c := newCLI(t, newFakeAPI(t, templatePages(t, &requested, pages...)).URL)
	res := c.run(append(args, "-o", "json")...)
	require.Zero(t, res.exitCode, res.stderr)
	var got struct {
		Count     int
		Templates []struct{ Title string } `json:"exercise_templates"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.stdout), &got))
	titles = []string{}
	for _, template := range got.Templates {
		titles = append(titles, template.Title)
	}
	assert.Equal(t, len(titles), got.Count)
	return titles, requested
}

// K17: an agent that does not find an exercise may create it a second time, and the API
// cannot delete it.
func TestSearchMatchesWordsInAnyOrder(t *testing.T) {
	library := [][]string{
		{"Incline Bench Press (Dumbbell)", "Bench Press (Barbell)", "Bench Dip"},
		{"Seated Incline Press", "Decline Press", "Incline Press (Machine)"},
	}
	tests := []struct {
		query string
		want  []string
	}{
		{"dumbbell incline", []string{"Incline Bench Press (Dumbbell)"}},
		{"PRESS  incl", []string{"Incline Bench Press (Dumbbell)", "Seated Incline Press", "Incline Press (Machine)"}},
		// The whole phrase comes first, as it did when only that matched.
		{"incline press", []string{"Seated Incline Press", "Incline Press (Machine)", "Incline Bench Press (Dumbbell)"}},
		{"bench press squat", []string{}},
		{"press press", []string{"Incline Bench Press (Dumbbell)", "Bench Press (Barbell)", "Seated Incline Press", "Decline Press", "Incline Press (Machine)"}},
		{"  ", []string{}}, // as before: no title has two spaces
		{"", []string{"Incline Bench Press (Dumbbell)", "Bench Press (Barbell)", "Bench Dip", "Seated Incline Press", "Decline Press", "Incline Press (Machine)"}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			titles, _ := findExercises(t, library, "exercise", "search", tt.query)

			assert.Equal(t, tt.want, titles)
		})
	}
}

// A script that takes the first match must not get another exercise than before, so a
// match of the whole phrase on a later page still comes first.
func TestSearchLimitKeepsThePhraseFirst(t *testing.T) {
	library := [][]string{
		{"Incline Bench Press"},
		{"Incline Press", "Low Incline Press"},
		{"High Incline Press"},
	}
	tests := []struct {
		limit     string
		want      []string
		requested []string
	}{
		{"1", []string{"Incline Press"}, []string{"1", "2"}},
		{"2", []string{"Incline Press", "Low Incline Press"}, []string{"1", "2"}},
		{"4", []string{"Incline Press", "Low Incline Press", "High Incline Press", "Incline Bench Press"}, []string{"1", "2", "3"}},
	}
	for _, tt := range tests {
		t.Run(tt.limit, func(t *testing.T) {
			titles, requested := findExercises(t, library, "exercise", "search", "incline press", "--limit", tt.limit)

			assert.Equal(t, tt.want, titles)
			assert.Equal(t, tt.requested, requested)
		})
	}
}

// --custom lists or finds only custom exercises, wherever they are in the library.
func TestCustomExercises(t *testing.T) {
	library := [][]string{{"Bench Press", "*My Press"}, {"Squat"}, {"*My Squat", "Row"}}
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"list", "--custom"}, []string{"My Press", "My Squat"}},
		{[]string{"list", "--custom", "--all"}, []string{"My Press", "My Squat"}},
		{[]string{"list", "--custom=false"}, []string{"Bench Press", "My Press"}}, // the first page, as without it
		{[]string{"search", "press", "--custom"}, []string{"My Press"}},
		{[]string{"search", "", "--custom"}, []string{"My Press", "My Squat"}},
		{[]string{"search", "row", "--custom"}, []string{}},
		{[]string{"search", "", "--custom", "--limit", "1"}, []string{"My Press"}},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			titles, _ := findExercises(t, library, append([]string{"exercise"}, tt.args...)...)

			assert.Equal(t, tt.want, titles)
		})
	}

	titles, _ := findExercises(t, [][]string{{"Bench Press"}}, "exercise", "list", "--custom")
	assert.Empty(t, titles)
}

// --custom reads every page, so a page number or size would be ignored.
func TestCustomCannotBeCombinedWithAPage(t *testing.T) {
	for _, flag := range []string{"--page=1", "--limit=50"} {
		api := newFakeAPI(t, respond(http.StatusOK, `{}`))

		res := newCLI(t, api.URL).run("exercise", "list", "--custom", flag)

		assert.Equal(t, 1, res.exitCode)
		assert.Contains(t, res.stderr, "none of the others can be")
		assert.Empty(t, api.requestKeys())
	}
}
