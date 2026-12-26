package workout

import (
	"bufio"
	"errors"
	"fmt"
	"io"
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
When you finish the workout, you are asked whether to save it to Hevy.

A blank workout starts with a search for its first exercise. Press a to add another
one during the workout. Press esc in the first search to cancel the workout.

Each exercise asks for what it measures: weight and reps, time, distance in meters,
floors or steps. Enter a time as m:ss, h:mm:ss or a number of seconds. A field you
leave empty is not saved. Press enter to save a set. Moving to another set or
exercise, adding one, or finishing also saves the values you typed.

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

	return runWorkout(cmd, client, os.Stdin, os.Stdout)
}

// runWorkout runs a session, shows how it ended on stdout and offers to save it, with
// the answer read from stdin. opts are added to the program's options.
func runWorkout(cmd *cobra.Command, client *api.Client, stdin io.Reader, stdout io.Writer, opts ...tea.ProgramOption) error {
	result, err := startSession(cmd, client, opts...)
	if err != nil {
		return err
	}

	if result == nil {
		fmt.Fprintln(stdout, "\nWorkout cancelled.")
		return nil
	}

	if result.Finished {
		fmt.Fprintln(stdout, "\nWorkout completed!")
		fmt.Fprintf(stdout, "Exercises: %d\n", len(result.Exercises))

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
		fmt.Fprintf(stdout, "Sets completed: %d/%d\n", completedSets, totalSets)

		// Save workout to Hevy unless --no-save is used
		if !startNoSave && completedSets > 0 {
			fmt.Fprint(stdout, "\nSave workout to Hevy? (yes/no): ")
			reader := bufio.NewReader(stdin)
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
				fmt.Fprintf(stdout, "\nWorkout saved successfully!\n")
				fmt.Fprintf(stdout, "ID: %s\n", output.Sanitize(workout.ID))
			} else {
				fmt.Fprintln(stdout, "\nWorkout not saved.")
			}
		} else if startNoSave {
			fmt.Fprintln(stdout, "\nWorkout not saved (--no-save flag used).")
		} else {
			fmt.Fprintln(stdout, "\nNo completed sets to save.")
		}
	} else {
		fmt.Fprintln(stdout, "\nWorkout cancelled.")
	}

	return nil
}

// startSession runs a session from the routine in --routine, or a blank one without
// that flag. opts are added to the program's options.
func startSession(cmd *cobra.Command, client *api.Client, opts ...tea.ProgramOption) (*tuiWorkout.SessionResult, error) {
	// Not a check for "": an empty value, such as from an unset variable in a
	// script, is a mistake and must not start a blank workout.
	if cmd.Flags().Changed("routine") {
		if err := cmdutil.CheckID("routine", startFromRoutine); err != nil {
			return nil, err
		}
		return runRoutineSession(client, startFromRoutine, opts...)
	}

	// Loaded before the session opens, so a failure ends the command with its error.
	templates, err := cmdutil.FetchAllExercises(client)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch exercises: %w", err)
	}
	result, err := tuiWorkout.RunBlankSession("New Workout", templates, opts...)
	if err != nil {
		return nil, fmt.Errorf("error running workout session: %w", err)
	}
	return result, nil
}

// runRoutineSession loads the routine and runs a session from it. opts are added
// to the program's options.
func runRoutineSession(client *api.Client, routineID string, opts ...tea.ProgramOption) (*tuiWorkout.SessionResult, error) {
	routine, err := client.GetRoutine(routineID)
	if err != nil {
		return nil, fmt.Errorf("failed to load routine: %w", err)
	}
	// A session from a routine cannot add an exercise, so it would have nothing to log.
	if len(routine.Exercises) == 0 {
		return nil, cmdutil.InvalidInputf("routine %q has no exercises to log; add one to it in Hevy, or start a blank workout without --routine", routine.Title)
	}
	types, err := loadExerciseTypes(client, routine)
	if err != nil {
		return nil, err
	}
	result, err := tuiWorkout.RunSessionFromRoutine(routine, types, opts...)
	if err != nil {
		return nil, fmt.Errorf("error running workout session: %w", err)
	}
	return result, nil
}

// loadExerciseTypes returns the type of each of the routine's exercises by template
// ID. The type says what a set measures, and the routine does not carry it. A
// template that no longer exists is left out, so its sets are logged as weight and
// reps.
func loadExerciseTypes(client *api.Client, routine *api.Routine) (map[string]string, error) {
	types := make(map[string]string)
	for _, ex := range routine.Exercises {
		if _, ok := types[ex.ExerciseTemplateID]; ok {
			continue
		}
		template, err := client.GetExerciseTemplate(ex.ExerciseTemplateID)
		if errors.Is(err, api.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("failed to load exercise %q: %w", ex.Title, err)
		}
		types[ex.ExerciseTemplateID] = template.Type
	}
	return types, nil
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
				completedSets = append(completedSets, api.CreateWorkoutSet{
					Type:            s.SetType,
					WeightKg:        s.Weight,
					Reps:            s.Reps,
					DistanceMeters:  s.DistanceMeters,
					DurationSeconds: s.DurationSeconds,
					CustomMetric:    s.CustomMetric,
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
