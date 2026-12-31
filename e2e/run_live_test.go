//go:build live

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLive is the live suite. Run it with "make e2e-live"; CONTRIBUTING.md says when.
func TestLive(t *testing.T) {
	key := os.Getenv("HEVYCLI_API_KEY")
	if key == "" {
		t.Skip("SKIPPED, nothing was tested: HEVYCLI_API_KEY is not set. " +
			"Set it to a Hevy API key (https://hevy.com/settings?developer) and run again.")
	}

	// HEVYCLI_E2E_REPO points the suite at another checkout.
	repo := os.Getenv("HEVYCLI_E2E_REPO")
	if repo == "" {
		repo = ".."
	}
	bin := filepath.Join(t.TempDir(), "hevycli")
	if err := Build(repo, bin); err != nil {
		t.Fatal(err)
	}

	s := newSuite(t, apiURL, key, bin)
	t.Logf("account has %d workouts, %d routines, %d folders, %d exercise templates",
		len(s.workouts), len(s.routines), len(s.folders), len(s.exercises))

	t.Run("workout count", s.workoutCount)
	t.Run("workout list", s.workoutList)
	t.Run("workout get", s.workoutGet)
	t.Run("workout events", s.workoutEvents)
	t.Run("routine list", s.routineList)
	t.Run("routine get", s.routineGet)
	t.Run("notes agree", s.notesAgree)
	t.Run("folder list", s.folderList)
	t.Run("folder get", s.folderGet)
	t.Run("exercise list", s.exerciseList)
	t.Run("exercise get", s.exerciseGet)
	t.Run("exercise search", s.exerciseSearch)
	t.Run("stats summary", s.statsSummary)
	t.Run("stats progress", s.statsProgress)
	t.Run("stats records", s.statsRecords)
	t.Run("config show", s.configShow)
	t.Run("local commands", s.localCommands)
	t.Run("errors", s.errors)

	if d := s.dropped.sorted(); len(d) > 0 {
		t.Logf("fields the API returns that the CLI's JSON leaves out:\n  %s", strings.Join(d, "\n  "))
	}
}
