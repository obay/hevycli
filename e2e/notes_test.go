package e2e

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// noteCount says how much an account has to check notesDisagree with.
type noteCount struct{ withNotes, withSeveral int }

// notesDisagree returns the position of each exercise whose notes and pinned_notes
// disagree. They agree when notes holds the text of every pinned note, in order, with
// only white space between them. hevycli refuses to update a record with a file where
// they disagree, so if the API sent such a record, the output of get could not be sent
// back. An exercise without pinned notes is left out: get prints no pinned_notes for it.
func notesDisagree(kind string, records []object) (positions []string, count noteCount) {
	for i, r := range records {
		for n, ex := range list(r, "exercises") {
			pinned := list(ex.(object), "pinned_notes")
			if len(pinned) == 0 {
				continue
			}
			count.withNotes++
			if len(pinned) > 1 {
				count.withSeveral++
			}
			rest, agree := strings.TrimSpace(str(ex.(object), "notes")), true
			for _, note := range pinned {
				var found bool
				rest, found = strings.CutPrefix(rest, strings.TrimSpace(str(note.(object), "content")))
				agree = agree && found
				rest = strings.TrimSpace(rest)
			}
			if !agree || rest != "" {
				positions = append(positions, fmt.Sprintf("%s[%d].exercises[%d]", kind, i, n))
			}
		}
	}
	return positions, count
}

// notesAgree checks the API's own records against the rule that workout update and
// routine update apply to a file. It only looks at what newSuite has read.
func (s *suite) notesAgree(t *testing.T) {
	for kind, records := range map[string][]object{"workouts": s.workouts, "routines": s.routines} {
		t.Run(kind, func(t *testing.T) {
			positions, count := notesDisagree(kind, records)
			for _, p := range positions {
				t.Errorf("%s: notes and pinned_notes disagree", p)
			}
			t.Logf("%d exercises have pinned notes, %d of them more than one", count.withNotes, count.withSeveral)
			if count.withNotes == 0 {
				t.Skip("no exercise has pinned notes, so nothing was checked")
			}
		})
	}
}

func TestNotesDisagree(t *testing.T) {
	var records []object
	if err := json.Unmarshal([]byte(`[
		{"exercises":[{"notes":"One\nTwo","pinned_notes":[{"content":"One"},{"content":"Two"}]},
			{"notes":"","pinned_notes":[]}, {"notes":"Old"}]},
		{"exercises":[{"notes":"One, Two","pinned_notes":[{"content":"One"},{"content":"Two"}]},
			{"notes":"One Two","pinned_notes":[{"content":"One"}]},
			{"notes":null,"pinned_notes":[{"content":"One"}]},
			{"notes":"Two One","pinned_notes":[{"content":"One"},{"content":"Two"}]}]}]`), &records); err != nil {
		t.Fatal(err)
	}
	positions, count := notesDisagree("workouts", records)
	want := []string{"workouts[1].exercises[0]", "workouts[1].exercises[1]", "workouts[1].exercises[2]", "workouts[1].exercises[3]"}
	if !slices.Equal(positions, want) {
		t.Errorf("got %v, want %v", positions, want)
	}
	if want := (noteCount{withNotes: 5, withSeveral: 3}); count != want {
		t.Errorf("got %+v, want %+v", count, want)
	}
}
