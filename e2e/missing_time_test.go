package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The API can leave out a time, or send null for it. The suite must then expect
// what hevycli prints for an unknown time, and not a date in the year 0 or 1.
func TestSuite_MissingTimes(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "hevycli")
	if err := Build("..", bin); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(account map[string][]object)
	}{
		{"every time sent", func(map[string][]object) {}},
		// The first workout is in every sample and holds the heaviest sets.
		{"first item without times", func(account map[string][]object) {
			dropTimes(account["workouts"][:1])
			dropTimes(account["routines"][:1])
			dropTimes(account["routine_folders"][:1])
		}},
		{"last item with null times", func(account map[string][]object) {
			for _, items := range account {
				nullTimes(items[len(items)-1:])
			}
		}},
		{"no times at all", func(account map[string][]object) {
			for _, items := range account {
				dropTimes(items)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := madeUpAccount()
			tc.change(account)
			s := newSuite(t, serveAccount(t, account), secretKey, bin)
			t.Run("workout list", s.workoutList)
			t.Run("workout get", s.workoutGet)
			t.Run("workout events", s.workoutEvents)
			t.Run("routine list", s.routineList)
			t.Run("routine get", s.routineGet)
			t.Run("folder list", s.folderList)
			t.Run("folder get", s.folderGet)
			t.Run("stats summary", s.statsSummary)
			t.Run("stats progress", s.statsProgress)
			t.Run("stats records", s.statsRecords)
		})
	}
}

var timeFields = []string{"start_time", "end_time", "created_at", "updated_at"}

func dropTimes(items []object) {
	for _, item := range items {
		for _, name := range timeFields {
			delete(item, name)
		}
	}
}

func nullTimes(items []object) {
	for _, item := range items {
		for _, name := range timeFields {
			if _, ok := item[name]; ok {
				item[name] = nil
			}
		}
	}
}

// madeUpAccount returns the lists of an account by their name in the API. The
// workouts are newest first, as the API sends them, and get lighter with age.
func madeUpAccount() map[string][]object {
	account := map[string][]object{}
	// The same day in UTC and in the suite's zone, so that this test does not
	// depend on which of the two workout list --since and --until use.
	newest := time.Date(2026, 3, 20, 5, 0, 0, 0, time.UTC)
	for i := range 5 {
		start := newest.AddDate(0, 0, -7*i)
		at := func(d time.Duration) string { return start.Add(d).Format(time.RFC3339) }
		exercises := func(titles ...string) []any {
			var list []any
			for n, title := range titles {
				list = append(list, object{
					"index": n, "title": title, "exercise_template_id": fmt.Sprintf("T%d", n),
					"sets": []any{object{"index": 0, "type": "normal", "weight_kg": 100 - 5*i - 20*n, "reps": 5 + i}},
				})
			}
			return list
		}
		account["workouts"] = append(account["workouts"], object{
			"id": fmt.Sprintf("workout%d", i), "title": fmt.Sprintf("Session %d", i),
			"start_time": at(0), "end_time": at(time.Hour), "created_at": at(time.Hour), "updated_at": at(time.Hour),
			"exercises": exercises("Squat", "Bench Press"),
		})
		account["routines"] = append(account["routines"], object{
			"id": fmt.Sprintf("routine%d", i), "title": fmt.Sprintf("Plan %d", i),
			"created_at": at(0), "updated_at": at(0), "exercises": exercises("Squat"),
		})
		account["routine_folders"] = append(account["routine_folders"], object{
			"id": i + 1, "title": fmt.Sprintf("Folder %d", i), "index": i,
			"created_at": at(0), "updated_at": at(0),
		})
	}
	// Only the first workout has this exercise.
	first := account["workouts"][0]
	first["exercises"] = append(first["exercises"].([]any), object{
		"index": 2, "title": "Deadlift", "exercise_template_id": "T2",
		"sets": []any{object{"index": 0, "type": "normal", "weight_kg": 180, "reps": 3}},
	})
	return account
}

// serveAccount serves account as the Hevy API does, for GET only, and returns
// the base URL.
func serveAccount(t *testing.T, account map[string][]object) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("the suite sent a %s request", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		name, id, _ := strings.Cut(strings.Trim(r.URL.Path, "/"), "/")
		items, key := account[name], name
		if name == "workouts" && id == "events" {
			items, key, id = nil, "events", ""
			for _, workout := range account["workouts"] {
				items = append(items, object{"type": "updated", "workout": workout})
			}
		}
		if id == "" {
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
			page, size = max(page, 1), max(size, 1)
			from, to := min((page-1)*size, len(items)), min(page*size, len(items))
			writeJSON(w, object{"page": page, "page_count": (len(items) + size - 1) / size, key: append([]object{}, items[from:to]...)})
			return
		}
		for _, item := range items {
			if fmt.Sprint(item["id"]) == id {
				if name == "routines" {
					item = object{"routine": item}
				}
				writeJSON(w, item)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
