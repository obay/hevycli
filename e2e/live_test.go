package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The checks of the live suite. TestLive in run_live_test.go runs them against
// the real API; a normal "go test ./..." runs some against a made-up account.
//
// It reads the account twice, once with plain GET requests (the API side) and
// once through the built binary (the CLI side), and compares the two. It never
// imports hevycli's own packages, so it can test any checkout's binary.
//
// The account is personal data, so failures name fields and positions, never
// values. To see values, run the failing command by hand.

const (
	apiURL = "https://api.hevyapp.com/v1"

	// The CLI runs in UTC+14, where most workouts fall on another calendar day
	// than in UTC, so a date printed in UTC by mistake is caught.
	zone = "Pacific/Kiritimati"

	missingID = "00000000-0000-0000-0000-000000000000"
	noMatch   = "no-such-exercise-zzz"
)

// newSuite reads the account behind the API at base and gets ready to compare it
// with the output of the binary bin.
func newSuite(t *testing.T, base, key, bin string) *suite {
	t.Helper()
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	limit := newRateLimit(t, time.Sleep)
	s := &suite{key: key, loc: loc, limit: limit, api: apiClient{base, key, limit}, home: t.TempDir(), bin: bin}
	s.workouts = s.api.all(t, "/workouts", "workouts", 10)
	s.routines = s.api.all(t, "/routines", "routines", 10)
	s.folders = s.api.all(t, "/routine_folders", "routine_folders", 10)
	s.exercises = s.api.all(t, "/exercise_templates", "exercise_templates", 100)
	return s
}

type suite struct {
	key, home, bin string
	loc            *time.Location
	limit          *rateLimit
	api            apiClient
	dropped        fieldSet

	workouts, routines, folders, exercises []object
}

// ---- Workouts ----

func (s *suite) workoutCount(t *testing.T) {
	want := len(s.workouts)
	got := s.json(t, "workout", "count")
	if n, _ := got["workout_count"].(float64); int(n) != want {
		t.Errorf("-o json: workout_count does not agree with the %d workouts the API lists", want)
	}
	mustContain(t, "table", s.ok(t, "workout", "count"), fmt.Sprintf("Total workouts: %d\n", want))
	if out := s.ok(t, "workout", "count", "-o", "plain"); strings.TrimSpace(out) != strconv.Itoa(want) {
		t.Error("-o plain: want only the count")
	}
}

func (s *suite) workoutList(t *testing.T) {
	need(t, s.workouts, "workouts")

	t.Run("all", func(t *testing.T) {
		s.checkList(t, s.json(t, "workout", "list", "--all"), "workouts", s.workouts)
	})
	t.Run("page", func(t *testing.T) {
		want := s.api.page(t, "/workouts", "workouts", 2, 3)
		s.checkList(t, s.json(t, "workout", "list", "--page", "2", "--limit", "3"), "workouts", want)
	})
	t.Run("human", func(t *testing.T) {
		s.checkRows(t, []string{"workout", "list", "--all"}, "workout(s)", s.workouts, func(w object) []string {
			return []string{str(w, "id"), s.day(w, "start_time")}
		})
	})

	// The README's own example: a date range covers the whole history, not just
	// the first page.
	t.Run("since", func(t *testing.T) {
		// The filter leaves out a workout without a start time: its day is unknown.
		workouts := dated(s.workouts)
		need(t, workouts, "workouts with a start time")
		oldest := workouts[0]
		for _, w := range workouts {
			if instant(w, "start_time").Before(instant(oldest, "start_time")) {
				oldest = w
			}
		}
		// A day early, so the time zone of the filter does not matter here.
		since := instant(oldest, "start_time").AddDate(0, 0, -1).Format(time.DateOnly)
		s.checkList(t, s.json(t, "workout", "list", "--since", since), "workouts", workouts)
	})

	// Dates on the command line are the user's days, as in the Date column.
	t.Run("one local day", func(t *testing.T) {
		var day string
		for _, w := range dated(s.workouts) {
			if d := s.day(w, "start_time"); d != instant(w, "start_time").UTC().Format(time.DateOnly) {
				day = d
				break
			}
		}
		if day == "" {
			t.Skip("no workout falls on different days in UTC and " + zone)
		}
		var want []object
		for _, w := range s.workouts {
			if s.day(w, "start_time") == day {
				want = append(want, w)
			}
		}
		s.checkList(t, s.json(t, "workout", "list", "--since", day, "--until", day), "workouts", want)
	})
}

func (s *suite) workoutGet(t *testing.T) {
	need(t, s.workouts, "workouts")
	for i, w := range sample(s.workouts) {
		id := str(w, "id")
		s.checkObject(t, fmt.Sprintf("workout %d", i), s.json(t, "workout", "get", id), s.api.get(t, "/workouts/"+id))
	}
	w := s.workouts[0]
	for _, format := range []string{"table", "plain"} {
		mustContain(t, format, s.ok(t, "workout", "get", str(w, "id"), "-o", format),
			"Workout: "+str(w, "title")+"\n",
			"Date: "+s.local(w, "start_time", "2006-01-02 15:04")+"\n",
			fmt.Sprintf("Exercises (%d):", len(list(w, "exercises"))),
		)
	}
	for _, w := range sample(s.workouts) {
		var want []string
		if !instant(w, "end_time").IsZero() {
			want = append(want, "End: "+s.local(w, "end_time", "2006-01-02 15:04")+"\n")
		}
		for _, exercise := range list(w, "exercises") {
			e, _ := exercise.(object)
			want = append(want, "Template: "+str(e, "exercise_template_id")+"\n")
			for _, set := range list(e, "sets") {
				set, _ := set.(object)
				if kg, ok := set["weight_kg"].(float64); ok {
					text := strconv.FormatFloat(kg, 'f', -1, 64)
					if !strings.Contains(text, ".") {
						text += ".0"
					}
					want = append(want, " "+text+" kg ")
				}
			}
		}
		mustContain(t, "table", s.ok(t, "workout", "get", str(w, "id")), want...)
	}
}

func (s *suite) workoutEvents(t *testing.T) {
	const since = "2000-01-01"
	events := s.api.all(t, "/workouts/events?since="+since+"T00:00:00Z", "events", 10)
	need(t, events, "workout events")
	known := map[string]string{} // workout ID -> event type
	for _, e := range events {
		known[eventWorkout(e)] = str(e, "type")
	}
	atLeast := min(len(events), 10) // one page, or everything

	t.Run("json", func(t *testing.T) {
		got := objects(t, s.json(t, "workout", "events", "--since", since), "events")
		if len(got) < atLeast {
			t.Fatalf("got %d events, want at least %d: the API has %d", len(got), atLeast, len(events))
		}
		for i, e := range got {
			if typ, ok := known[eventWorkout(e)]; !ok || typ != str(e, "type") {
				t.Errorf("event %d: workout ID or type does not match any event of the API", i)
			}
			for _, name := range []string{"timestamp", "deleted_at"} {
				if v, ok := e[name]; ok {
					checkTime(t, fmt.Sprintf("events[%d].%s", i, name), v)
				}
			}
		}
	})
	for _, format := range []string{"table", "plain"} {
		t.Run(format, func(t *testing.T) {
			out := s.ok(t, "workout", "events", "--since", since, "-o", format)
			n := 0
			for id := range known {
				if strings.Contains(out, id) {
					n++
				}
			}
			if n < min(len(known), atLeast) {
				t.Errorf("output names %d of the API's workouts, want at least %d", n, min(len(known), atLeast))
			}
		})
	}
}

// eventWorkout returns the ID of the workout an event is about, for each shape
// an event can have: updated, deleted, and the CLI's flat one.
func eventWorkout(e object) string {
	if w, ok := e["workout"].(object); ok {
		return str(w, "id")
	}
	if id := str(e, "workout_id"); id != "" {
		return id
	}
	return str(e, "id")
}

// ---- Routines and folders ----

func (s *suite) routineList(t *testing.T) {
	need(t, s.routines, "routines")
	s.checkList(t, s.json(t, "routine", "list", "--all"), "routines", s.routines)
	want := s.api.page(t, "/routines", "routines", 2, 3)
	s.checkList(t, s.json(t, "routine", "list", "--page", "2", "--limit", "3"), "routines", want)
	s.checkRows(t, []string{"routine", "list", "--all"}, "routine(s)", s.routines, func(r object) []string {
		return []string{str(r, "id"), s.day(r, "updated_at")}
	})
}

func (s *suite) routineGet(t *testing.T) {
	need(t, s.routines, "routines")
	for i, r := range sample(s.routines) {
		id := str(r, "id")
		want, _ := s.api.get(t, "/routines/"+id)["routine"].(object)
		s.checkObject(t, fmt.Sprintf("routine %d", i), s.json(t, "routine", "get", id), want)
	}
	r := s.routines[0]
	for _, format := range []string{"table", "plain"} {
		mustContain(t, format, s.ok(t, "routine", "get", str(r, "id"), "-o", format),
			"Routine: "+str(r, "title")+"\n",
			"Updated: "+s.day(r, "updated_at")+"\n",
			fmt.Sprintf("Exercises (%d):", len(list(r, "exercises"))),
		)
	}
}

func (s *suite) folderList(t *testing.T) {
	need(t, s.folders, "folders")
	s.checkList(t, s.json(t, "folder", "list", "--all"), "routine_folders", s.folders)
	want := s.api.page(t, "/routine_folders", "routine_folders", 1, 1)
	s.checkList(t, s.json(t, "folder", "list", "--page", "1", "--limit", "1"), "routine_folders", want)
	s.checkRows(t, []string{"folder", "list", "--all"}, "folder(s)", s.folders, func(f object) []string {
		return []string{number(f, "id"), s.day(f, "updated_at")}
	})
}

func (s *suite) folderGet(t *testing.T) {
	need(t, s.folders, "folders")
	for i, f := range sample(s.folders) {
		id := number(f, "id")
		s.checkObject(t, fmt.Sprintf("folder %d", i), s.json(t, "folder", "get", id), s.api.get(t, "/routine_folders/"+id))
	}
	f := s.folders[0]
	for _, format := range []string{"table", "plain"} {
		mustContain(t, format, s.ok(t, "folder", "get", number(f, "id"), "-o", format),
			"Folder: "+str(f, "title")+"\n",
			"Updated: "+s.day(f, "updated_at")+"\n",
		)
	}
}

// ---- Exercises ----

func (s *suite) exerciseList(t *testing.T) {
	need(t, s.exercises, "exercise templates")
	s.checkList(t, s.json(t, "exercise", "list", "--all"), "exercise_templates", s.exercises)
	var custom []object
	for _, e := range s.exercises {
		if e["is_custom"] == true {
			custom = append(custom, e)
		}
	}
	s.checkList(t, s.json(t, "exercise", "list", "--custom"), "exercise_templates", custom)
	s.checkList(t, s.json(t, "exercise", "search", "", "--custom", "--limit", "1000"), "exercise_templates", custom)
	want := s.api.page(t, "/exercise_templates", "exercise_templates", 2, 3)
	s.checkList(t, s.json(t, "exercise", "list", "--page", "2", "--limit", "3"), "exercise_templates", want)
	s.checkRows(t, []string{"exercise", "list", "--page", "2", "--limit", "3"}, "exercise(s)", want, func(e object) []string {
		return []string{str(e, "id"), str(e, "primary_muscle_group")}
	})
}

func (s *suite) exerciseGet(t *testing.T) {
	need(t, s.exercises, "exercise templates")
	for i, e := range []object{s.exercises[0], s.exercises[len(s.exercises)-1]} {
		id := str(e, "id")
		s.checkObject(t, fmt.Sprintf("exercise %d", i), s.json(t, "exercise", "get", id), s.api.get(t, "/exercise_templates/"+id))
	}
	e := s.exercises[0]
	for _, format := range []string{"table", "plain"} {
		mustContain(t, format, s.ok(t, "exercise", "get", str(e, "id"), "-o", format),
			"Exercise: "+str(e, "title")+"\n", "ID: "+str(e, "id")+"\n")
	}
}

func (s *suite) exerciseSearch(t *testing.T) {
	var press, chest []object
	for _, e := range s.exercises {
		if !strings.Contains(strings.ToLower(str(e, "title")), "press") {
			continue
		}
		press = append(press, e)
		muscles := []any{e["primary_muscle_group"]}
		muscles = append(muscles, list(e, "secondary_muscle_groups")...)
		if slices.Contains(muscles, any("chest")) {
			chest = append(chest, e)
		}
	}
	if len(press) < 5 || len(chest) == 0 {
		t.Fatal("the API's exercise library has almost no press exercises")
	}
	s.checkList(t, s.json(t, "exercise", "search", "PRESS", "--limit", "5"), "exercise_templates", press[:5])
	s.checkList(t, s.json(t, "exercise", "search", "press", "--muscle", "chest", "--limit", "1000"), "exercise_templates", chest)
	s.checkList(t, s.json(t, "exercise", "search", noMatch), "exercise_templates", nil)

	// The whole query first, then its words in any order.
	var whole, words []object
	for _, e := range s.exercises {
		switch title := strings.ToLower(str(e, "title")); {
		case strings.Contains(title, "incline bench"):
			whole = append(whole, e)
		case strings.Contains(title, "incline") && strings.Contains(title, "bench"):
			words = append(words, e)
		}
	}
	s.checkList(t, s.json(t, "exercise", "search", "incline bench", "--limit", "1000"), "exercise_templates", append(whole, words...))
	s.checkList(t, s.json(t, "exercise", "search", "bench incline", "--limit", "1"), "exercise_templates", firstWith(s.exercises, "bench", "incline"))
	s.checkRows(t, []string{"exercise", "search", "press", "--limit", "5"}, "exercise(s)", press[:5], func(e object) []string {
		return []string{str(e, "id"), str(e, "primary_muscle_group")}
	})
}

// firstWith returns the first exercise with both words in its title.
func firstWith(exercises []object, a, b string) []object {
	for _, e := range exercises {
		title := strings.ToLower(str(e, "title"))
		if strings.Contains(title, a) && strings.Contains(title, b) {
			return []object{e}
		}
	}
	return nil
}

// ---- Stats ----

func (s *suite) statsSummary(t *testing.T) {
	var sets int
	var volume float64
	names := map[string]bool{}
	for _, w := range s.workouts {
		for _, ex := range list(w, "exercises") {
			names[str(ex.(object), "title")] = true
			for _, set := range list(ex.(object), "sets") {
				sets++
				weight, _ := set.(object)["weight_kg"].(float64)
				reps, _ := set.(object)["reps"].(float64)
				volume += weight * reps
			}
		}
	}

	got := s.json(t, "stats", "summary", "--period", "all")
	for path, want := range map[string]float64{
		"workouts.total":         float64(len(s.workouts)),
		"exercises.total_sets":   float64(sets),
		"exercises.unique_count": float64(len(names)),
		"volume.total_kg":        volume,
	} {
		group, name, _ := strings.Cut(path, ".")
		section, _ := got[group].(object)
		if v, ok := section[name].(float64); !ok || math.Abs(v-want) > 0.01 {
			t.Errorf("-o json: %s does not agree with the workouts the API lists", path)
		}
	}
	for _, period := range []string{"week", "month", "year", "all"} {
		p, _ := s.json(t, "stats", "summary", "--period", period)["period"].(object)
		start, err1 := time.Parse(time.DateOnly, str(p, "start"))
		end, err2 := time.Parse(time.DateOnly, str(p, "end"))
		if err1 != nil || err2 != nil || start.After(end) {
			t.Errorf("--period %s: period start and end are not two ordered dates", period)
		}
		if workouts := dated(s.workouts); period == "all" && len(workouts) > 0 {
			first := s.day(workouts[0], "start_time")
			for _, w := range workouts {
				first = min(first, s.day(w, "start_time"))
			}
			if str(p, "start") != first {
				t.Error("--period all: the period does not start on the day of the first workout")
			}
		}
	}
	mustContain(t, "table", s.ok(t, "stats", "summary", "--period", "all"),
		fmt.Sprintf("Total workouts:      %d\n", len(s.workouts)),
		fmt.Sprintf("Total sets:          %d\n", sets))
}

func (s *suite) statsProgress(t *testing.T) {
	// The command leaves out a workout without a start time: its day is unknown.
	workouts := dated(s.workouts)
	// The heaviest set decides the exercise, so there is something to plot.
	name, heaviest := "", 0.0
	eachWeight(workouts, func(_ object, exercise string, kg float64) {
		if kg > heaviest {
			name, heaviest = exercise, kg
		}
	})
	if name == "" {
		t.Skip("the account has no set with a weight and a known day")
	}
	// The command matches part of a name, ignoring case.
	best := map[string]float64{}
	eachWeight(workouts, func(w object, exercise string, kg float64) {
		if strings.Contains(strings.ToLower(exercise), strings.ToLower(name)) {
			best[s.day(w, "start_time")] = max(best[s.day(w, "start_time")], kg)
		}
	})

	points := objects(t, s.json(t, "stats", "progress", name), "data_points")
	if len(points) != len(best) {
		t.Errorf("-o json: %d data points, want one for each of the %d local days", len(points), len(best))
	}
	last := ""
	for i, p := range points {
		date := str(p, "date")
		v, _ := p["value"].(float64)
		if want, ok := best[date]; !ok || math.Abs(v-want) > 0.01 {
			t.Errorf("-o json: data point %d is not the best weight of a local day", i)
		}
		if date <= last {
			t.Errorf("-o json: data point %d is out of order", i)
		}
		last = date
	}
	s.progressReps(t, name)
	for _, metric := range []string{"volume", "1rm"} {
		if got := str(s.json(t, "stats", "progress", name, "--metric", metric), "metric"); got != metric {
			t.Errorf("--metric %s: the output names another metric", metric)
		}
	}
	mustContain(t, "table", s.ok(t, "stats", "progress", name), last)
}

// progressReps checks that --metric reps is the most reps at the heaviest weight
// of each local day, over the sets that have reps.
func (s *suite) progressReps(t *testing.T, name string) {
	type top struct{ kg, reps float64 }
	want := map[string]top{}
	for _, w := range dated(s.workouts) {
		day := s.day(w, "start_time")
		for _, ex := range list(w, "exercises") {
			if !strings.Contains(strings.ToLower(str(ex.(object), "title")), strings.ToLower(name)) {
				continue
			}
			for _, set := range list(ex.(object), "sets") {
				kg, _ := set.(object)["weight_kg"].(float64)
				reps, _ := set.(object)["reps"].(float64)
				if best := want[day]; reps > 0 && (kg > best.kg || kg == best.kg && reps > best.reps) {
					want[day] = top{kg, reps}
				}
			}
		}
	}
	if len(want) == 0 {
		return // no reps, so the command has nothing to plot
	}

	out := s.json(t, "stats", "progress", name, "--metric", "reps")
	if str(out, "metric") != "reps" {
		t.Error("--metric reps: the output names another metric")
	}
	points := objects(t, out, "data_points")
	if len(points) != len(want) {
		t.Errorf("--metric reps: %d data points, want one for each of the %d local days with reps", len(points), len(want))
	}
	for i, p := range points {
		best, ok := want[str(p, "date")]
		if v, _ := p["value"].(float64); !ok || v != best.reps {
			t.Errorf("--metric reps: data point %d is not the most reps at the heaviest weight of a local day", i)
		}
	}
}

func (s *suite) statsRecords(t *testing.T) {
	days := map[string]any{} // workout ID -> date in JSON, null when the day is unknown
	for _, w := range s.workouts {
		days[str(w, "id")] = nil
	}
	for _, w := range dated(s.workouts) {
		days[str(w, "id")] = s.day(w, "start_time")
	}
	best := map[string]float64{}
	eachWeight(s.workouts, func(_ object, exercise string, kg float64) { best[exercise] = max(best[exercise], kg) })
	if len(best) == 0 {
		t.Skip("the account has no set with a weight")
	}

	t.Run("json", func(t *testing.T) {
		weights := 0
		for i, r := range objects(t, s.json(t, "stats", "records", "--limit", "1000"), "personal_records") {
			if day, ok := days[str(r, "workout_id")]; !ok || day != r["date"] {
				t.Errorf("record %d: date is not the local day of its workout", i)
			}
			if str(r, "record_type") != "weight" {
				continue
			}
			weights++
			if v, _ := r["value"].(float64); math.Abs(v-best[str(r, "exercise")]) > 0.051 { // one decimal
				t.Errorf("record %d: value is not the heaviest set of its exercise", i)
			}
		}
		if weights != len(best) {
			t.Errorf("%d weight records, want one for each of the %d exercises with a weight", weights, len(best))
		}
	})
	t.Run("table", func(t *testing.T) {
		date := `\d{4}-\d{2}-\d{2}`
		if len(dated(s.workouts)) < len(s.workouts) {
			date += `| -` // the record can be from a workout without a start time
		}
		if out := s.ok(t, "stats", "records", "--limit", "1"); !regexp.MustCompile(`(` + date + `)\n`).MatchString(out) {
			t.Error("no record with a date in the output")
		}
	})
	t.Run("json without a match", func(t *testing.T) {
		s.json(t, "stats", "records", "--exercise", noMatch)
	})
}

// eachWeight calls f for every set of workouts that has a weight.
func eachWeight(workouts []object, f func(workout object, exercise string, kg float64)) {
	for _, w := range workouts {
		for _, ex := range list(w, "exercises") {
			for _, set := range list(ex.(object), "sets") {
				if kg, _ := set.(object)["weight_kg"].(float64); kg > 0 {
					f(w, str(ex.(object), "title"), kg)
				}
			}
		}
	}
}

// ---- Commands that stay on this machine ----

func (s *suite) configShow(t *testing.T) {
	t.Run("human", func(t *testing.T) {
		res := s.run(t, "config", "show")
		if strings.Contains(res.Stdout+res.Stderr, s.key) {
			t.Fatal("the output shows the API key in full")
		}
		if res.ExitCode != 0 {
			t.Fatalf("exit code %d", res.ExitCode)
		}
		mustContain(t, "human", res.Stdout, "key: '***", "output_format: table", "units: metric")
	})
	t.Run("json", func(t *testing.T) {
		if got := s.json(t, "config", "show"); len(got) == 0 {
			t.Error("the JSON is empty")
		}
	})
}

func (s *suite) localCommands(t *testing.T) {
	mustContain(t, "version", s.ok(t, "version"), "hevycli ")
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		mustContain(t, "completion "+shell, s.ok(t, "completion", shell), "hevycli")
	}
}

// ---- Errors ----

// The exit codes and error codes are the ones the README documents.
func (s *suite) errors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		key  string
		exit int
		code string
	}{
		{"workout not found", []string{"workout", "get", missingID}, s.key, 6, "NOT_FOUND"},
		{"routine not found", []string{"routine", "get", missingID}, s.key, 6, "NOT_FOUND"},
		{"folder not found", []string{"folder", "get", "1"}, s.key, 6, "NOT_FOUND"},
		{"exercise not found", []string{"exercise", "get", missingID}, s.key, 6, "NOT_FOUND"},
		{"wrong API key", []string{"workout", "count"}, missingID, 3, "INVALID_API_KEY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := s.runAs(t, tc.key, append(tc.args, "-o", "json")...)
			if res.ExitCode != tc.exit {
				t.Errorf("exit code %d, want %d", res.ExitCode, tc.exit)
			}
			if res.Stdout != "" {
				t.Error("a failure wrote to stdout")
			}
			var body struct {
				Error struct{ Code, Message, Timestamp string }
			}
			if err := json.Unmarshal([]byte(res.Stderr), &body); err != nil {
				t.Fatalf("stderr is not one JSON document: %v", err)
			}
			if body.Error.Code != tc.code {
				t.Errorf("error code %q, want %q", body.Error.Code, tc.code)
			}
			if body.Error.Message == "" {
				t.Error("no error message")
			}
			checkTime(t, "error.timestamp", body.Error.Timestamp)
		})
	}
}

// ---- Running the CLI ----

func (s *suite) run(t *testing.T, args ...string) Result {
	t.Helper()
	return s.runAs(t, s.key, args...)
}

// runAs runs the CLI with an empty home directory and none of the caller's
// HEVYCLI_* settings, so only the binary and the account decide the output.
func (s *suite) runAs(t *testing.T, key string, args ...string) Result {
	t.Helper()
	env := []string{"HOME=" + s.home, "USERPROFILE=" + s.home, "TZ=" + zone, "NO_COLOR=1", "HEVYCLI_API_KEY=" + key}
	if s.api.base != apiURL { // a live run tests the binary's own default
		env = append(env, "HEVYCLI_API_BASE_URL="+s.api.base)
	}
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "NO_PROXY", "no_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR", "SYSTEMROOT"} {
		if v, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+v)
		}
	}
	res, err := Runner{Bin: s.bin, Env: env, Limit: s.limit}.Run(args...)
	if err != nil {
		s.limit.giveUp(t, err)
	}
	return res
}

// ok runs a command that must succeed and returns its stdout.
func (s *suite) ok(t *testing.T, args ...string) string {
	t.Helper()
	res := s.run(t, args...)
	if res.ExitCode != 0 {
		t.Fatal(failure(args, res))
	}
	return res.Stdout
}

// json runs a command with -o json; stdout must be exactly one JSON object.
func (s *suite) json(t *testing.T, args ...string) object {
	t.Helper()
	var v object
	if err := json.Unmarshal([]byte(s.ok(t, append(args, "-o", "json")...)), &v); err != nil {
		t.Fatalf("hevycli %s -o json: stdout is not one JSON object", strings.Join(args[:2], " "))
	}
	return v
}

// ---- Reading the API ----

func (c apiClient) get(t *testing.T, path string) object {
	t.Helper()
	v, err := c.fetch(path)
	if err != nil {
		c.limit.giveUp(t, err)
	}
	return v
}

func (c apiClient) page(t *testing.T, path, name string, page, size int) []object {
	t.Helper()
	return apiObjects(t, c.get(t, withPage(path, page, size)), name)
}

// all reads every page of a list.
func (c apiClient) all(t *testing.T, path, name string, size int) []object {
	t.Helper()
	var items []object
	for page := 1; ; page++ {
		body := c.get(t, withPage(path, page, size))
		items = append(items, apiObjects(t, body, name)...)
		if count, _ := body["page_count"].(float64); page >= int(count) {
			return items
		}
	}
}

func withPage(path string, page, size int) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + url.Values{"page": {strconv.Itoa(page)}, "pageSize": {strconv.Itoa(size)}}.Encode()
}

// ---- Comparing ----

// checkList compares a JSON list of the CLI, item by item and in order, with
// what the API returned.
func (s *suite) checkList(t *testing.T, got object, name string, want []object) {
	t.Helper()
	items := objects(t, got, name)
	if n, ok := got["count"].(float64); ok && int(n) != len(items) {
		t.Errorf("count is %d but %s has %d items", int(n), name, len(items))
	}
	if len(items) != len(want) {
		t.Errorf("%s has %d items, want %d", name, len(items), len(want))
		return
	}
	for i := range items {
		s.checkObject(t, fmt.Sprintf("%s[%d]", name, i), items[i], want[i])
	}
}

// checkObject checks that every field the CLI prints has the API's value, and
// notes the API's fields that the CLI leaves out.
func (s *suite) checkObject(t *testing.T, path string, got, want object) {
	t.Helper()
	s.compare(t, path, path, got, want)
}

// identity fields must be printed; other fields may be left out, but are noted.
var identity = []string{"id", "title", "start_time", "end_time", "created_at", "updated_at",
	"exercises", "sets", "exercise_template_id", "type", "weight_kg", "reps", "primary_muscle_group"}

func (s *suite) compare(t *testing.T, path, field string, got, want any) {
	t.Helper()
	switch want := want.(type) {
	case object:
		g, ok := got.(object)
		if !ok {
			t.Errorf("%s is not an object", path)
			return
		}
		for name, v := range want {
			if _, printed := g[name]; printed || blank(v) {
				continue
			}
			if slices.Contains(identity, name) {
				t.Errorf("%s.%s is missing", path, name)
			}
			s.dropped.add(regexp.MustCompile(`\d+`).ReplaceAllString(path, "") + "." + name)
		}
		for name, v := range g {
			if blank(v) && blank(want[name]) {
				continue
			}
			if _, ok := want[name]; !ok {
				t.Errorf("%s.%s is not a field of the API", path, name)
				continue
			}
			s.compare(t, path+"."+name, name, v, want[name])
		}
	case []any:
		g, _ := got.([]any)
		if len(g) != len(want) {
			t.Errorf("%s has %d items, want %d", path, len(g), len(want))
			return
		}
		for i := range want {
			s.compare(t, fmt.Sprintf("%s[%d]", path, i), field, g[i], want[i])
		}
	case string:
		if !strings.HasSuffix(field, "_at") && !strings.HasSuffix(field, "_time") {
			if got != want {
				t.Errorf("%s differs from the API", path)
			}
			return
		}
		at := checkTime(t, path, got)
		if api, err := time.Parse(time.RFC3339, want); err != nil || !at.Equal(api) {
			t.Errorf("%s is not the instant the API returned", path)
		}
	case float64:
		// The API may return fractional reps and seconds; the CLI uses integers.
		if g, ok := got.(float64); !ok || (g != want && !(g == math.Round(want) && (field == "reps" || field == "duration_seconds"))) {
			t.Errorf("%s differs from the API", path)
		}
	default:
		if got != want {
			t.Errorf("%s differs from the API", path)
		}
	}
}

// blank reports whether a JSON value says nothing, so that leaving it out, as
// omitempty does, loses nothing.
func blank(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	}
	return false
}

// checkTime checks that v is an RFC3339 time in UTC, the format of every time
// in JSON output.
func checkTime(t *testing.T, path string, v any) time.Time {
	t.Helper()
	text, _ := v.(string)
	at, err := time.Parse(time.RFC3339, text)
	if err != nil || !strings.HasSuffix(text, "Z") {
		t.Errorf("%s is not an RFC3339 time in UTC", path)
	}
	return at
}

var (
	// dashColumn matches a dash alone in a column, of a table or of plain text.
	dashColumn = regexp.MustCompile(`(^|[\s|])-([\s|]|$)`)
	// zeroDate matches the zero time printed as a date. A dash in another column,
	// such as the duration, must not hide it.
	zeroDate = regexp.MustCompile(`\b000[01]-\d{2}-\d{2}\b`)
)

// checkRows runs a list command as a table and as plain text. Each item must
// have a line that holds all of its cells, and the table a total.
func (s *suite) checkRows(t *testing.T, args []string, unit string, want []object, cells func(object) []string) {
	t.Helper()
	for _, format := range []string{"table", "plain"} {
		out := s.ok(t, append(slices.Clone(args), "-o", format)...)
		lines := strings.Split(out, "\n")
		for i, item := range want {
			if !slices.ContainsFunc(lines, func(line string) bool {
				for _, cell := range cells(item) {
					// Every ID holds a dash, so a missing time needs a column of its own.
					if !strings.Contains(line, cell) || cell == "-" && (!dashColumn.MatchString(line) || zeroDate.MatchString(line)) {
						return false
					}
				}
				return true
			}) {
				t.Errorf("-o %s: no line shows the ID and date or group of item %d", format, i)
			}
		}
		if format == "table" {
			mustContain(t, format, out, fmt.Sprintf(" %d %s\n", len(want), unit))
		}
	}
}

func mustContain(t *testing.T, format, out string, want ...string) {
	t.Helper()
	for i, w := range want {
		if !strings.Contains(out, w) {
			// Only a label such as "Date:" is safe to print, not what follows it.
			label, _, ok := strings.Cut(w, ":")
			if !ok {
				label = fmt.Sprintf("expected text %d", i)
			}
			t.Errorf("%s: %q is missing or has another value", format, label)
		}
	}
}

// ---- Small helpers ----

func need(t *testing.T, items []object, what string) {
	t.Helper()
	if len(items) == 0 {
		t.Skipf("the account has no %s", what)
	}
}

// sample returns the first, middle and last item.
func sample(items []object) []object {
	picked := []object{items[0]}
	if n := len(items); n > 2 {
		picked = append(picked, items[n/2])
	}
	if n := len(items); n > 1 {
		picked = append(picked, items[n-1])
	}
	return picked
}

// apiObjects is objects for a response of the API, where null counts as an
// empty list: only the CLI promises [].
func apiObjects(t *testing.T, o object, name string) []object {
	t.Helper()
	if v, ok := o[name]; ok && v == nil {
		return nil
	}
	return objects(t, o, name)
}

// objects returns the list called name. null is not a list: the CLI prints an
// empty list as [].
func objects(t *testing.T, o object, name string) []object {
	t.Helper()
	v, ok := o[name]
	if !ok {
		t.Fatalf("no %q in the JSON", name)
	}
	raw, ok := v.([]any)
	if !ok {
		t.Fatalf("%q is not a list", name)
	}
	items := make([]object, len(raw))
	for i := range raw {
		if items[i], ok = raw[i].(object); !ok {
			t.Fatalf("%s[%d] is not an object", name, i)
		}
	}
	return items
}

func str(o object, name string) string {
	v, _ := o[name].(string)
	return v
}

func number(o object, name string) string {
	v, _ := o[name].(float64)
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func list(o object, name string) []any {
	v, _ := o[name].([]any)
	return v
}

// instant is a time the API sent, or the zero time if it sent none.
func instant(o object, name string) time.Time {
	at, _ := time.Parse(time.RFC3339, str(o, name))
	return at
}

// dated returns the workouts that have a start time.
func dated(workouts []object) []object {
	return slices.DeleteFunc(slices.Clone(workouts), func(w object) bool {
		return instant(w, "start_time").IsZero()
	})
}

// day is the calendar day of a time, as human output shows it.
func (s *suite) day(o object, name string) string {
	return s.local(o, name, time.DateOnly)
}

// local is a time as human output shows it: in the zone the CLI runs in, or a
// dash if the API sent none.
func (s *suite) local(o object, name, layout string) string {
	at := instant(o, name)
	if at.IsZero() {
		return "-"
	}
	return at.In(s.loc).Format(layout)
}

type fieldSet map[string]bool

func (f *fieldSet) add(name string) {
	if *f == nil {
		*f = fieldSet{}
	}
	(*f)[name] = true
}

func (f fieldSet) sorted() []string {
	names := make([]string, 0, len(f))
	for name := range f {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
