package cmdutil

import (
	"strings"

	"github.com/obay/hevycli/internal/api"
)

// CheckNotes refuses an exercise whose notes and pinned_notes disagree. The API
// ignores notes when pinned_notes is sent, so an edit made only to notes would be
// lost. index is the exercise's position in the file, from 0.
func CheckNotes(index int, notes *string, pinned []api.ExerciseNoteInput) error {
	if notes == nil || pinned == nil || notesAgree(*notes, pinned) {
		return nil
	}
	return InvalidInputf(`exercise %d: "notes" and "pinned_notes" disagree, and Hevy would ignore "notes"; nothing was sent. `+
		`Edit "pinned_notes" and remove "notes" from the exercise, or remove "pinned_notes" to send "notes" as its only note`, index+1)
}

// notesAgree reports whether notes holds the text of every pinned note, in order,
// with only white space between them.
func notesAgree(notes string, pinned []api.ExerciseNoteInput) bool {
	rest := strings.TrimSpace(notes)
	for _, note := range pinned {
		after, found := strings.CutPrefix(rest, strings.TrimSpace(note.Content))
		if !found {
			return false
		}
		rest = strings.TrimSpace(after)
	}
	return rest == ""
}
