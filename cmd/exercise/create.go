package exercise

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

var (
	exerciseCreateTitle     string
	exerciseCreateType      string
	exerciseCreateMuscle    string
	exerciseCreateEquipment string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a custom exercise",
	Long: `Create a new custom exercise template.

You can create from a JSON file or using command-line flags.

JSON file format:
{
  "exercise": {
    "title": "My Custom Exercise",
    "exercise_type": "weight_reps",
    "muscle_group": "chest",
    "equipment_category": "barbell",
    "other_muscles": ["triceps", "shoulders"]
  }
}

Fields:
  title                     text, required
  exercise_type             weight_reps, reps_only, bodyweight_reps,
                            bodyweight_assisted_reps, duration, weight_duration,
                            distance_duration or short_distance_weight; required
  muscle_group              chest, shoulders, biceps, triceps, forearms, lats,
                            upper_back, traps, lower_back, abdominals, quadriceps,
                            hamstrings, glutes, calves, abductors, adductors, cardio,
                            neck, full_body or other; required
  equipment_category        none, barbell, dumbbell, kettlebell, machine, plate,
                            resistance_band, suspension or other; required
  other_muscles             list of further muscle groups

--title, --type, --muscle and --equipment take the same values, and override the file.

Search first with "hevycli exercise search <query>": the Hevy API cannot delete an
exercise. A free account can have 7 custom exercises.`,
	Example: `  hevycli exercise create --title "Cable Fly" --muscle chest --equipment machine
  hevycli exercise create --file exercise.json                                    # Create from a JSON file
  hevycli exercise create --file - < exercise.json                                # Read standard input`,
	RunE: runExerciseCreate,
}

func init() {
	createCmd.Flags().StringP("file", "f", "", "JSON file with exercise data, or - for standard input")
	createCmd.Flags().StringVar(&exerciseCreateTitle, "title", "", "Exercise title")
	createCmd.Flags().StringVar(&exerciseCreateType, "type", "weight_reps", "Exercise type")
	createCmd.Flags().StringVar(&exerciseCreateMuscle, "muscle", "", "Primary muscle group")
	createCmd.Flags().StringVar(&exerciseCreateEquipment, "equipment", "none", "Equipment category")
}

func runExerciseCreate(cmd *cobra.Command, args []string) error {
	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	var req api.CreateCustomExerciseRequest

	// An empty --file, such as from an unset variable, is a file that cannot be read,
	// not a request to use the flags alone.
	fromFile := cmd.Flags().Changed("file")
	if fromFile {
		data, err := cmdutil.ReadInputFile(cmd)
		if err != nil {
			return err
		}

		if err := cmdutil.ParseRecord("exercise", data, &req, &req.Exercise); err != nil {
			return err
		}
	} else {
		// Build from flags
		if exerciseCreateTitle == "" {
			return cmdutil.InvalidInputf("--title is required when not using --file")
		}
		if exerciseCreateMuscle == "" {
			return cmdutil.InvalidInputf("--muscle is required when not using --file")
		}

		req = api.CreateCustomExerciseRequest{
			Exercise: api.CreateCustomExerciseData{
				Title:             exerciseCreateTitle,
				ExerciseType:      api.ExerciseType(exerciseCreateType),
				MuscleGroup:       api.MuscleGroup(exerciseCreateMuscle),
				EquipmentCategory: api.EquipmentCategory(exerciseCreateEquipment),
			},
		}
	}

	// Override with flags if provided
	if cmd.Flags().Changed("title") && exerciseCreateTitle != "" {
		req.Exercise.Title = exerciseCreateTitle
	}
	if cmd.Flags().Changed("type") {
		req.Exercise.ExerciseType = api.ExerciseType(exerciseCreateType)
	}
	if cmd.Flags().Changed("muscle") {
		req.Exercise.MuscleGroup = api.MuscleGroup(exerciseCreateMuscle)
	}
	if cmd.Flags().Changed("equipment") {
		req.Exercise.EquipmentCategory = api.EquipmentCategory(exerciseCreateEquipment)
	}

	req.Exercise.Title, err = cmdutil.CleanTitle("exercise", req.Exercise.Title)
	if err != nil {
		return err
	}

	if err := checkFields(req.Exercise, fromFile); err != nil {
		return err
	}

	// Create the exercise
	exercise, err := client.CreateCustomExercise(&req)
	if err != nil {
		return fmt.Errorf("failed to create exercise: %w", err)
	}

	steps := []string{cmdutil.Step(cmd, "exercise list", nil, "--custom")}
	if printer.Structured() {
		return printer.PrintSaved("exercise", exercise.ID, exercise, steps...)
	}

	output.Println("Custom exercise created successfully!")
	output.Printf("ID: %s\n", output.Sanitize(exercise.ID))
	output.Printf("Title: %s\n", output.Sanitize(exercise.Title))
	output.Printf("Type: %s\n", output.Sanitize(exercise.Type))
	output.Printf("Primary Muscle: %s\n", output.Sanitize(exercise.PrimaryMuscleGroup))
	output.Printf("Equipment: %s\n", output.Sanitize(exercise.Equipment))
	printer.PrintText("Secondary Muscles", strings.Join(exercise.SecondaryMuscleGroups, ", "))
	printer.PrintText("Custom", yesNo(exercise.IsCustom))

	printer.Next(steps)
	return printer.Saved("exercise", exercise.ID)
}

// checkFields refuses an exercise without a type, muscle or equipment. Hevy has a fixed
// list of values for each, and an exercise that was created wrong cannot be deleted
// through the API. The error names the fields of the file only when there is one.
func checkFields(exercise api.CreateCustomExerciseData, fromFile bool) error {
	var missing, emptyFlags []string
	for _, field := range []struct{ value, key, flag string }{
		{string(exercise.ExerciseType), "exercise_type", "--type"},
		{string(exercise.MuscleGroup), "muscle_group", "--muscle"},
		{string(exercise.EquipmentCategory), "equipment_category", "--equipment"},
	} {
		if strings.TrimSpace(field.value) == "" {
			missing = append(missing, fmt.Sprintf(`"%s" (or %s)`, field.key, field.flag))
			emptyFlags = append(emptyFlags, field.flag+" cannot be empty")
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if !fromFile {
		return cmdutil.InvalidInputf("%s; nothing was sent", strings.Join(emptyFlags, ", "))
	}
	return cmdutil.InvalidInputf("the exercise has no %s; nothing was sent. Add what is missing to the file or give it with the flag",
		strings.Join(missing, ", no "))
}
