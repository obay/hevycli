package workout

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
	tuiWorkout "github.com/obay/hevycli/internal/tui/workout"
)

var (
	startFromRoutine string
	startNoSave      bool
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start an interactive workout session",
	Long: `Start an interactive workout session in the terminal.

You can start a blank workout or use an existing routine as a template.
When you finish the workout, it will be saved to Hevy automatically.

Examples:
  hevycli workout start                           # Start blank workout
  hevycli workout start --routine <routine-id>    # Start from routine
  hevycli workout start --no-save                 # Don't save to Hevy`,
	RunE: runStart,
}

func init() {
	startCmd.Flags().StringVar(&startFromRoutine, "routine", "", "Start from routine ID")
	startCmd.Flags().BoolVar(&startNoSave, "no-save", false, "Don't save workout to Hevy when finished")
	Cmd.AddCommand(startCmd)
}

func runStart(cmd *cobra.Command, args []string) error {
	client, _, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	var result *tuiWorkout.SessionResult

	if startFromRoutine != "" {
		if err := cmdutil.CheckID("routine", startFromRoutine); err != nil {
			return err
		}

		result, err = runRoutineSession(client, startFromRoutine)
		if err != nil {
			return err
		}
	} else {
		// Blank workout with example structure
		result, err = tuiWorkout.RunSession("New Workout", []tuiWorkout.ExerciseData{
			{
				Template: api.ExerciseTemplate{Title: "Exercise 1"},
				Sets: []tuiWorkout.SetData{
					{SetType: api.SetTypeNormal},
					{SetType: api.SetTypeNormal},
					{SetType: api.SetTypeNormal},
				},
			},
		})
		if err != nil {
			return fmt.Errorf("error running workout session: %w", err)
		}
	}

	if result == nil {
		fmt.Println("\nWorkout cancelled.")
		return nil
	}

	if result.Finished {
		fmt.Println("\nWorkout completed!")
		fmt.Printf("Exercises: %d\n", len(result.Exercises))

		totalSets := 0
		completedSets := 0
		for _, ex := range result.Exercises {
			totalSets += len(ex.Sets)
			for _, s := range ex.Sets {
				if s.Complete {
					completedSets++
				}
			}
		}
		fmt.Printf("Sets completed: %d/%d\n", completedSets, totalSets)

		// Save workout to Hevy unless --no-save is used
		if !startNoSave && completedSets > 0 {
			fmt.Print("\nSave workout to Hevy? (yes/no): ")
			reader := bufio.NewReader(os.Stdin)
			response, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			response = strings.TrimSpace(strings.ToLower(response))
			if response == "yes" || response == "y" {
				workout, err := saveWorkoutToHevy(client, result)
				if err != nil {
					return fmt.Errorf("failed to save workout: %w", err)
				}
				fmt.Printf("\nWorkout saved successfully!\n")
				fmt.Printf("ID: %s\n", output.Sanitize(workout.ID))
			} else {
				fmt.Println("\nWorkout not saved.")
			}
		} else if startNoSave {
			fmt.Println("\nWorkout not saved (--no-save flag used).")
		} else {
			fmt.Println("\nNo completed sets to save.")
		}
	} else {
		fmt.Println("\nWorkout cancelled.")
	}

	return nil
}

// runRoutineSession loads the routine and runs a session from it. opts are added
// to the program's options.
func runRoutineSession(client *api.Client, routineID string, opts ...tea.ProgramOption) (*tuiWorkout.SessionResult, error) {
	routine, err := client.GetRoutine(routineID)
	if err != nil {
		return nil, fmt.Errorf("failed to load routine: %w", err)
	}
	result, err := tuiWorkout.RunSessionFromRoutine(routine, opts...)
	if err != nil {
		return nil, fmt.Errorf("error running workout session: %w", err)
	}
	return result, nil
}

// saveWorkoutToHevy converts the session result to an API request and saves it
func saveWorkoutToHevy(client *api.Client, result *tuiWorkout.SessionResult) (*api.Workout, error) {
	// Build the exercises for the API request
	apiExercises := make([]api.CreateWorkoutExercise, 0)

	for _, ex := range result.Exercises {
		// Only include exercises with at least one completed set
		completedSets := make([]api.CreateWorkoutSet, 0)
		for _, s := range ex.Sets {
			if s.Complete {
				weight := s.Weight
				reps := s.Reps
				completedSets = append(completedSets, api.CreateWorkoutSet{
					Type:     s.SetType,
					WeightKg: &weight,
					Reps:     &reps,
				})
			}
		}

		if len(completedSets) > 0 {
			// The API saves notes as a single note, so it is sent only when
			// there are no separate notes.
			var notes *string
			var pinnedNotes []api.ExerciseNoteInput
			if len(ex.PinnedNotes) > 0 {
				for _, note := range ex.PinnedNotes {
					pinnedNotes = append(pinnedNotes, api.ExerciseNoteInput{Content: note.Content})
				}
			} else if ex.Notes != "" {
				notes = &ex.Notes
			}

			apiExercises = append(apiExercises, api.CreateWorkoutExercise{
				ExerciseTemplateID: ex.Template.ID,
				SupersetID:         ex.SupersetID,
				Notes:              notes,
				PinnedNotes:        pinnedNotes,
				Sets:               completedSets,
			})
		}
	}

	if len(apiExercises) == 0 {
		return nil, fmt.Errorf("no completed exercises to save")
	}

	req := &api.CreateWorkoutRequest{
		Workout: api.CreateWorkoutData{
			Title:     result.Title,
			StartTime: result.StartTime.Format(time.RFC3339),
			EndTime:   result.EndTime.Format(time.RFC3339),
			Exercises: apiExercises,
		},
	}

	return client.CreateWorkout(req)
}
