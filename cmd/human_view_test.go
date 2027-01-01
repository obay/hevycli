package cmd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The human view holds every field that JSON has. The tables below say how each field is
// shown: a field without an entry fails, and so does anything in the view that no field
// stands behind.

// humanZone is the time zone of these tests. It is not UTC, and not a whole hour from it.
const humanZone = "Asia/Kolkata"

// humanNotYet are the views with a row per record, which scripts read line by line. They
// change once, together with --full: see "Short lists" in docs/plan.md.
var humanNotYet = []string{"workout list", "workout events", "routine list", "exercise list", "exercise search", "folder list", "stats records"}

// humanAsText are the commands that print the same text with -o json, until axi is switched on.
var humanAsText = []string{"version", "config set"}

// form says how a value of the JSON looks in the view.
type form func(value any) string

func same(value any) string { return fmt.Sprint(value) }
func fromOne(value any) string {
	n, _ := value.(json.Number).Int64()
	return strconv.FormatInt(n+1, 10)
}
func yesNo(value any) string {
	if value == true {
		return "Yes"
	}
	return "No"
}

// decimal is a stored number, exact, with at least one decimal.
func decimal(unit string) form {
	return func(value any) string {
		number := value.(json.Number).String()
		if !strings.Contains(number, ".") {
			number += ".0"
		}
		return number + unit
	}
}

// at is a time in humanZone.
func at(layout string) form {
	return func(value any) string {
		zone, err := time.LoadLocation(humanZone)
		if err != nil {
			panic(err)
		}
		parsed, err := time.Parse(time.RFC3339, value.(string))
		if err != nil {
			panic(err)
		}
		return parsed.In(zone).Format(layout)
	}
}

func seconds(value any) string {
	return map[string]string{"0": "0s", "45": "45s", "90": "1m 30s", "465": "7m 45s", "3605": "1h 0m 5s"}[same(value)]
}

func repRange(value any) string {
	object := value.(map[string]any)
	return fmt.Sprintf("%v-%v", object["start"], object["end"])
}

func joined(value any) string {
	var all []string
	for _, item := range value.([]any) {
		all = append(all, fmt.Sprint(item))
	}
	return strings.Join(all, ", ")
}

const (
	day    = "2006-01-02"
	minute = "2006-01-02 15:04"
)

// shown is where a field of a record is in its view: under one of the labels, or in the
// column of one of these names, for sets.
type shown struct {
	labels string // several, with | between them: get and create use different ones
	form   form
	// verbose is the form with --verbose, if it differs.
	verbose form
}

var exact = at(time.RFC3339)

// recordFields is the table for workouts, routines, exercises and folders. A path is the
// name of the field in JSON; the fields of a set are those of one line of its table.
var recordFields = map[string]shown{
	"id":                      {"ID", same, nil},
	"title":                   {"Title|Workout|Routine|Exercise|Folder", same, nil},
	"description":             {"Description", same, nil},
	"routine_id":              {"Routine", same, nil},
	"folder_id":               {"Folder", same, nil},
	"start_time":              {"Date|Start", at(minute), exact},
	"end_time":                {"End", at(minute), exact},
	"created_at":              {"Created", at(minute), exact},
	"updated_at":              {"Updated", at(minute), exact},
	"index":                   {"Index", same, nil},
	"type":                    {"Type", same, nil},
	"primary_muscle_group":    {"Primary Muscle", same, nil},
	"secondary_muscle_groups": {"Secondary Muscles", joined, nil},
	"equipment":               {"Equipment", same, nil},
	"is_custom":               {"Custom", yesNo, nil},

	"exercises[].index":                {"Number", fromOne, nil},
	"exercises[].title":                {"Heading", same, nil},
	"exercises[].notes":                {"Notes", same, nil},
	"exercises[].exercise_template_id": {"Template", same, nil},
	"exercises[].superset_id":          {"Superset", same, nil},
	"exercises[].rest_seconds":         {"Rest", seconds, nil},

	"exercises[].pinned_notes[].content":    {"Content", same, nil},
	"exercises[].pinned_notes[].id":         {"Note ref", same, nil},
	"exercises[].pinned_notes[].created_at": {"created", at(minute), exact},

	"exercises[].sets[].index":            {"Set", fromOne, nil},
	"exercises[].sets[].type":             {"Type", same, nil},
	"exercises[].sets[].weight_kg":        {"Weight", decimal(" kg"), nil},
	"exercises[].sets[].reps":             {"Reps", same, nil},
	"exercises[].sets[].rep_range":        {"Rep Range|Reps", repRange, nil},
	"exercises[].sets[].rpe":              {"RPE", decimal(""), nil},
	"exercises[].sets[].distance_meters":  {"Distance", func(value any) string { return same(value) + " m" }, nil},
	"exercises[].sets[].duration_seconds": {"Duration", seconds, nil},
	"exercises[].sets[].custom_metric":    {"Custom Metric", same, nil},
}

// humanForms are the forms that one command has kept, because scripts may read them.
var humanForms = map[string]form{
	"routine get created_at":    at(day),
	"routine get updated_at":    at(day),
	"folder get created_at":     at(day),
	"folder get updated_at":     at(day),
	"workout create start_time": exact,
	"workout create end_time":   exact,
	"workout update start_time": exact,
	"workout update end_time":   exact,
}

// computed are the figures in the view that are computed from the fields beside them.
var computed = map[string]bool{"Duration": true, "Exercises": true, "exercises[]/Sets": true}

// leaves returns the fields of a JSON value by their path, with the place of each item of
// a list in it. A rep range and a list of words are one field each.
func leaves(prefix string, value any, into map[string]any) {
	switch value := value.(type) {
	case map[string]any:
		if strings.HasSuffix(prefix, "rep_range.") {
			into[strings.TrimSuffix(prefix, ".")] = value
			return
		}
		for name, field := range value {
			leaves(prefix+name+".", field, into)
		}
	case []any:
		if len(value) > 0 {
			if _, object := value[0].(map[string]any); !object {
				into[strings.TrimSuffix(prefix, ".")] = value
			}
		}
		for i, item := range value {
			if _, object := item.(map[string]any); object {
				leaves(fmt.Sprintf("%s[%d].", strings.TrimSuffix(prefix, "."), i), item, into)
			}
		}
	default:
		into[strings.TrimSuffix(prefix, ".")] = value
	}
}

func jsonLeaves(t *testing.T, text string) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	require.NoError(t, decoder.Decode(&value), text)
	fields := map[string]any{}
	leaves("", value, fields)
	return fields
}

// readView reads the view of a record as a person does: a label and what is beside it, a
// numbered exercise with its lines, and a table of sets with its headings. The keys are
// like the paths of the JSON, with the label after a slash.
func readView(t *testing.T, view string) map[string]string {
	t.Helper()
	read := map[string]string{}
	add := func(key, value string) {
		_, twice := read[key]
		require.False(t, twice, "%s is there twice", key)
		read[key] = value
	}
	place, last := "", ""
	exercises, notes, sets := 0, 0, 0
	var headings []string
	for _, line := range strings.Split(strings.TrimSuffix(view, "\n"), "\n") {
		inExercise := exercises > 0
		switch {
		case strings.HasSuffix(line, " successfully!"), regexp.MustCompile(`^-+$|^ *[┌├└]`).MatchString(line):
			last = ""
		case line == "" && last != "Description" && last != place+"/Notes":
			last = ""
		case regexp.MustCompile(`^Exercises \(\d+\):$`).MatchString(line):
			if text, ok := read["Description"]; ok {
				read["Description"] = strings.TrimSuffix(text, "\n") // the empty line before this one
			}
			add("Exercises", line[len("Exercises ("):len(line)-len("):")])
		case regexp.MustCompile(`^\d+\. `).MatchString(line):
			place = fmt.Sprintf("exercises[%d]", exercises)
			exercises, notes, sets, headings = exercises+1, 0, 0, nil
			number, title, _ := strings.Cut(line, ". ")
			add(place+"/Number", number)
			add(place+"/Heading", title)
			last = ""
		case strings.HasPrefix(line, "   │"):
			cells := strings.Split(strings.Trim(line, " │"), "│")
			if headings == nil {
				for _, cell := range cells {
					headings = append(headings, strings.TrimSpace(cell))
				}
				continue
			}
			require.Len(t, cells, len(headings), line)
			for i, cell := range cells {
				if value := strings.TrimSpace(cell); value != "-" {
					add(fmt.Sprintf("%s.sets[%d]/%s", place, sets, headings[i]), value)
				}
			}
			sets++
		case inExercise && regexp.MustCompile(`^ +Note ref: `).MatchString(line):
			key := fmt.Sprintf("%s.pinned_notes[%d]", place, notes)
			ref, created, _ := strings.Cut(strings.TrimSpace(line), ", created ")
			add(key+"/Note ref", strings.TrimPrefix(ref, "Note ref: "))
			add(key+"/created", created)
			if read[key+"/Content"] == "" { // a single note is the same text as Notes
				add(key+"/Content", read[place+"/Notes"])
			}
			notes++
			last = ""
		case inExercise && regexp.MustCompile(`^   Separate notes \(\d+\):$`).MatchString(line):
			last = ""
		case inExercise && regexp.MustCompile(`^     \d+\. `).MatchString(line):
			_, content, _ := strings.Cut(line, ". ")
			last = fmt.Sprintf("%s.pinned_notes[%d]/Content", place, notes)
			add(last, content)
		case inExercise && strings.HasPrefix(line, "        ") && strings.HasSuffix(last, "/Content"):
			read[last] += "\n" + strings.TrimPrefix(line, "        ")
		case regexp.MustCompile(`^( {3})?[A-Z][A-Za-z ]*: `).MatchString(line) && strings.HasPrefix(line, " ") == inExercise:
			label, value, _ := strings.Cut(strings.TrimPrefix(line, "   "), ": ")
			last = label
			if inExercise {
				last = place + "/" + label
			}
			add(last, value)
		case last != "":
			read[last] += "\n" + line
		default:
			t.Errorf("a line that is neither a label, a heading nor a table: %q", line)
		}
	}
	return read
}

var anyIndex = regexp.MustCompile(`\[\d+\]`)

// compareRecord fails unless view has every field of the JSON, and nothing else.
func compareRecord(t *testing.T, command, asJSON, view string, verbose bool) {
	t.Helper()
	read := readView(t, view)
	for path, value := range jsonLeaves(t, asJSON) {
		pattern := anyIndex.ReplaceAllString(path, "[]")
		field, ok := recordFields[pattern]
		if !assert.True(t, ok, "no entry in recordFields for %s", pattern) {
			continue
		}
		want := field.form(value)
		if kept := humanForms[command+" "+pattern]; kept != nil {
			want = kept(value)
		}
		if verbose && field.verbose != nil {
			want = field.verbose(value)
		}
		place := ""
		if i := strings.LastIndex(path, "."); i >= 0 {
			place = path[:i] + "/"
		}
		found := false
		for _, label := range strings.Split(field.labels, "|") {
			if got, ok := read[place+label]; ok {
				assert.Equal(t, want, got, "%s, shown as %s", path, label)
				delete(read, place+label)
				found = true
				break
			}
		}
		assert.True(t, found, "%s (%v) is not in the view", path, value)
	}
	for key, value := range read {
		if !computed[anyIndex.ReplaceAllString(key, "[]")] {
			t.Errorf("%q: %q is in the view, and not in the JSON", key, value)
		}
	}
}

// A record with every field that hevycli knows, and one with as few as Hevy can send.
const (
	humanExercises = `[{"index":0,"title":"Bench Press (Barbell)","notes":"Elbows tucked\nPause: 2 s","exercise_template_id":"79D0BB3A","superset_id":0,"rest_seconds":90,` +
		`"pinned_notes":[{"id":"n1","content":"Elbows tucked","created_at":"2026-12-01T09:00:00Z"},{"id":"n2","content":"Pause: 2 s","created_at":"2026-12-02T20:30:15Z"}],` +
		`"sets":[{"index":0,"type":"warmup","weight_kg":40,"reps":10},{"index":1,"type":"normal","weight_kg":62.25,"reps":8,"rpe":8.5},{"index":2,"type":"dropset","weight_kg":0.125,"rep_range":{"start":8,"end":12.5}}]},` +
		`{"index":1,"title":"Rowing Machine","notes":"Easy","pinned_notes":[{"id":"n3","content":"Easy","created_at":"2026-12-01T09:00:00Z"}],"exercise_template_id":"0222DB42","rest_seconds":0,` +
		`"sets":[{"index":0,"type":"normal","distance_meters":2000.5,"duration_seconds":465},{"index":1,"type":"failure","duration_seconds":3605}]},` +
		`{"index":2,"title":"Stairs","exercise_template_id":"0222DB43","superset_id":12,"rest_seconds":45,` +
		`"pinned_notes":[{"id":"n4","content":"One\nTwo","created_at":"2026-12-01T09:00:00Z"},{"id":"n5","content":"Three","created_at":"2026-12-01T09:00:00Z"}],` +
		`"sets":[{"index":0,"type":"normal","custom_metric":50,"reps":10,"rep_range":{"start":8,"end":12}}]},` +
		`{"index":3,"title":"Nothing done","exercise_template_id":"0222DB44","sets":[]}]`
	humanWorkout = `{"id":"w1","title":"Push Day","description":"Felt strong.\n\nslept: well","routine_id":"r1","start_time":"2026-12-20T09:00:00Z","end_time":"2026-12-20T10:15:30Z",` +
		`"created_at":"2026-12-20T20:16:00Z","updated_at":"2026-12-21T08:00:00Z","exercises":` + humanExercises + `}`
	humanRoutine = `{"routine":{"id":"r1","title":"Push Day A","folder_id":42,"created_at":"2026-11-20T20:16:00Z","updated_at":"2026-12-21T08:00:00Z","exercises":` + humanExercises + `}}`
	humanFolder  = `{"id":42,"title":"Push Pull","index":3,"created_at":"2026-11-20T20:16:00Z","updated_at":"2026-12-21T08:00:00Z"}`
	// One of several notes is the same as the whole text.
	humanSameNote = `{"id":"w1","title":"Push Day","exercises":[{"index":0,"title":"Row","notes":"Easy","exercise_template_id":"0222DB42",` +
		`"pinned_notes":[{"id":"n1","content":"Easy","created_at":"2026-12-01T09:00:00Z"},{"id":"n2","content":"Slow","created_at":"2026-12-01T09:00:00Z"}],"sets":[]}]}`
	humanLeast = `{"id":"x1","title":"Bare","exercises":[]}`
)

var humanRecords = map[string][]axiRun{
	"workout get":     {{"full", "w1", 200, humanWorkout}, {"least", "w1", 200, humanLeast}, {"same note", "w1", 200, humanSameNote}},
	"workout create":  {{"full", "--file FILE", 200, humanWorkout}, {"least", "--file FILE", 200, humanLeast}},
	"workout update":  {{"full", "w1 --file FILE", 200, humanWorkout}, {"least", "w1 --file FILE", 200, humanLeast}},
	"routine get":     {{"full", "r1", 200, humanRoutine}, {"least", "r1", 200, `{"routine":` + humanLeast + `}`}},
	"routine create":  {{"full", "--file FILE", 200, humanRoutine}, {"least", "--file FILE", 200, `{"routine":` + humanLeast + `}`}},
	"routine update":  {{"full", "r1 --file FILE", 200, humanRoutine}, {"least", "r1 --file FILE", 200, `{"routine":` + humanLeast + `}`}},
	"exercise get":    {{"full", "05293BCA", 200, axiExercise}, {"least", "1", 200, `{"id":"1","title":"Plank","primary_muscle_group":"abdominals"}`}},
	"exercise create": {{"full", "--file FILE", 200, `{"id":"c1","is_custom":true}`}},
	"folder get":      {{"full", "42", 200, humanFolder}},
	"folder create":   {{"full", "Push", 200, humanFolder}},
}

// Fields of the figures, by command: what is printed for each, label and value together.
var humanFigures = map[string]map[string]string{
	"workout count": {"workout_count": "Total workouts: %v\n"},
	"stats summary": {
		"period.start":                      "Workout Summary (%v to ",
		"period.end":                        " to %v)",
		"workouts.total":                    "Total workouts:      %v\n",
		"workouts.average_duration_minutes": "Average duration:    %.0f min\n",
		"workouts.total_duration_hours":     "Total time:          %.1f hours\n",
		"volume.total_kg":                   "Total volume:        %.0f kg\n",
		"volume.average_per_workout_kg":     "Avg per workout:     %.0f kg\n",
		"exercises.unique_count":            "Unique exercises:    %v\n",
		"exercises.total_sets":              "Total sets:          %v\n",
		"exercises.most_frequent[].name":    ". %v (",
		"exercises.most_frequent[].count":   " (%v)\n",
		"consistency.workouts_per_week":     "Workouts/week:       %.1f\n",
		"consistency.longest_streak_days":   "Longest streak:      %v days\n",
		"consistency.current_streak_days":   "Current streak:      %v days\n",
	},
	"stats progress": {
		"exercise":                 "Progress: %v\n",
		"metric":                   "Metric: %v (",
		"unit":                     " (%v)\n",
		"data_points[].date":       "   %v    ",
		"data_points[].value":      "    %s\n",
		"analysis.starting_value":  "Starting:    %s ",
		"analysis.current_value":   "Current:     %s ",
		"analysis.absolute_change": "Change:      %s (",
		"analysis.percent_change":  " (%s%%)\n",
		"analysis.trend":           "Trend:       %s\n",
	},
	"config show": {
		"config_file":           "# Configuration file: %v\n",
		"api.key":               "    key: '%v'\n",
		"api.base_url":          "    base_url: %v\n",
		"display.output_format": "    output_format: %v\n",
		"display.color":         "    color: %v\n",
		"display.units":         "    units: %v\n",
		"display.date_format":   "    date_format: \"%v\"\n",
		"display.time_format":   "    time_format: \"%v\"\n",
	},
}

// humanFigureRuns are the runs for humanFigures.
var humanFigureRuns = map[string][]string{
	"workout count":  {""},
	"stats summary":  {"--period all"},
	"stats progress": {"bench", "bench --metric 1rm", "bench --metric volume", "bench --metric reps", "stairs --metric reps"},
	"config show":    {""},
}

// Every command shows a person what it has in JSON, or is on one of the two lists.
func TestHumanViewHasEveryCommand(t *testing.T) {
	for _, command := range allCommands(rootCmd) {
		found, _, err := rootCmd.Find(strings.Fields(command))
		require.NoError(t, err)
		times := 0
		for _, there := range []bool{humanRecords[command] != nil, humanFigures[command] != nil, contains(humanNotYet, command), contains(humanAsText, command), removed(found)} {
			if there {
				times++
			}
		}
		assert.Equal(t, 1, times, "%s has to be in one of the tables of this file", command)
	}
}

func contains(all []string, one string) bool {
	return strings.Contains("|"+strings.Join(all, "|")+"|", "|"+one+"|")
}

func removed(command *cobra.Command) bool { return command.Short == "Removed" }

func TestHumanViewOfRecords(t *testing.T) {
	for command, runs := range humanRecords {
		for _, run := range runs {
			t.Run(command+"/"+run.name, func(t *testing.T) {
				t.Parallel()
				c := newCLI(t, newFakeAPI(t, respond(run.status, run.reply)).URL)
				c.env = []string{"TZ=" + humanZone}
				args := run.arguments(t, command)
				asJSON := c.start(append(args, "-o", "json", "--quiet")...) // without the next commands
				require.Zero(t, asJSON.exitCode, asJSON.stderr)

				for _, verbose := range []bool{false, true} {
					flag := "--verbose=" + strconv.FormatBool(verbose)

					res := c.start(append(args, flag)...)

					require.Zero(t, res.exitCode, res.stderr)
					assert.Empty(t, res.stderr)
					view, _, hasNext := strings.Cut(res.stdout, "\nNext:\n")
					assert.Equal(t, strings.HasSuffix(command, "create"), hasNext)
					compareRecord(t, command, asJSON.stdout, dropMissing(view), verbose)
				}
			})
		}
	}
}

// Weights in pounds are rounded to one decimal, and are the only values that change.
func TestHumanViewInPounds(t *testing.T) {
	for _, args := range [][]string{{"workout", "get", "w1"}, {"routine", "get", "r1"}} {
		reply := map[string]string{"workout": humanWorkout, "routine": humanRoutine}[args[0]]
		c := newCLI(t, newFakeAPI(t, respond(200, reply)).URL)
		inKg := c.start(args...)

		c.env = []string{"HEVYCLI_UNITS=imperial"}
		res := c.start(args...)

		require.Zero(t, res.exitCode, res.stderr)
		weights := regexp.MustCompile(`[0-9.]+ (kg|lbs) +│`)
		assert.Equal(t, []string{"40.0 kg", "62.25 kg", "0.125 kg"}, cells(weights.FindAllString(inKg.stdout, -1)))
		assert.Equal(t, []string{"88.2 lbs", "137.2 lbs", "0.3 lbs"}, cells(weights.FindAllString(res.stdout, -1)))
		words := func(view string) []string {
			return strings.Fields(regexp.MustCompile(`[─┬┼┴]+|[0-9.]+ (kg|lbs)`).ReplaceAllString(view, ""))
		}
		assert.Equal(t, words(inKg.stdout), words(res.stdout))
	}
}

func cells(found []string) []string {
	for i, cell := range found {
		found[i] = strings.TrimRight(cell, " │")
	}
	return found
}

// dropMissing removes the lines that say that Hevy sent no value.
func dropMissing(view string) string {
	return regexp.MustCompile(`(?m)^(Date|Start|End|Duration|Created|Updated|Equipment|Primary Muscle|Type): -?\n`).ReplaceAllString(view, "")
}

// A script that looks for "ID:", as in the reply to a create, finds one line.
func TestHumanViewHasOneID(t *testing.T) {
	for command, runs := range humanRecords {
		c := newCLI(t, newFakeAPI(t, respond(200, runs[0].reply)).URL)

		res := c.start(runs[0].arguments(t, command)...)

		assert.Equal(t, 1, strings.Count(res.stdout, "ID:"), res.stdout)
	}
}

func TestHumanViewOfFigures(t *testing.T) {
	const history = `{"id":"w0","title":"Earlier","start_time":"2026-12-13T09:00:00Z","end_time":"2026-12-13T09:50:00Z","exercises":[` +
		`{"index":0,"title":"Bench Press (Barbell)","exercise_template_id":"79D0BB3A","sets":[{"index":0,"type":"normal","weight_kg":60.125,"reps":5}]}]}`
	const long = `{"id":"w9","title":"Long name","start_time":"2026-12-14T09:00:00Z","end_time":"2026-12-14T09:50:00Z","exercises":[` +
		`{"index":0,"title":"Single Arm Something Press With A Long Name","exercise_template_id":"79D0BB3B","sets":[{"index":0,"type":"normal","weight_kg":20,"reps":5}]}]}`
	for command, runs := range humanFigureRuns {
		for _, args := range runs {
			t.Run(command+" "+args, func(t *testing.T) {
				t.Parallel()
				reply := axiPage("workouts", humanWorkout, long, history)
				if command == "workout count" {
					reply = `{"workout_count":42}`
				}
				c := newCLI(t, newFakeAPI(t, respond(200, reply)).URL)
				c.env = []string{"TZ=" + humanZone}
				line := append(strings.Fields(command), strings.Fields(args)...)
				asJSON := c.start(append(line, "-o", "json")...)
				require.Zero(t, asJSON.exitCode, asJSON.stderr)

				res := c.start(append(line, "--quiet")...)

				require.Zero(t, res.exitCode, res.stderr)
				compareFigures(t, command, asJSON.stdout, res.stdout)
			})
		}
	}
}

// compareFigures fails unless view has every field of the JSON with its label.
func compareFigures(t *testing.T, command, asJSON, view string) {
	t.Helper()
	fields := jsonLeaves(t, asJSON)
	for path, value := range fields {
		pattern := anyIndex.ReplaceAllString(path, "[]")
		format, ok := humanFigures[command][pattern]
		if !assert.True(t, ok, "no entry in humanFigures for %s", pattern) {
			continue
		}
		want := ""
		number, isNumber := value.(json.Number)
		switch {
		case strings.Contains(format, "%."):
			n, _ := number.Float64()
			want = fmt.Sprintf(format, n)
		case strings.Contains(format, "%s") && isNumber:
			text := decimal("")(value)
			if strings.Contains(pattern, "_change") && !strings.HasPrefix(text, "-") && number.String() != "0" {
				text = "+" + text
			}
			want = fmt.Sprintf(format, text)
		case pattern == "analysis.trend":
			emoji := map[any]string{"increasing": "📈", "decreasing": "📉"}[value]
			if emoji == "" {
				emoji = "➡️"
			}
			want = fmt.Sprintf(format, emoji+" "+strings.ReplaceAll(value.(string), "_", " "))
		default:
			want = fmt.Sprintf(format, value)
		}
		assert.Contains(t, view, want, path)
	}
}
