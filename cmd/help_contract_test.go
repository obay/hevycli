package cmd

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// helpPages returns every command that has help: hevycli, the groups, and the commands
// that are not removed.
func helpPages(parent *cobra.Command) []*cobra.Command {
	pages := []*cobra.Command{parent}
	for _, c := range parent.Commands() {
		if !removed(c) && c.Name() != "help" {
			pages = append(pages, helpPages(c)...)
		}
	}
	return pages
}

// helpText returns what --help prints for a command.
func helpText(t *testing.T, path string) string {
	t.Helper()
	res := newCLI(t, defaultURL).start(append(strings.Fields(path)[1:], "--help")...)
	require.Zero(t, res.exitCode, res.stderr)
	return res.stdout
}

// examplesIn returns the command lines below Examples: in help.
func examplesIn(help string) []string {
	_, rest, _ := strings.Cut(help, "\nExamples:\n")
	block, _, _ := strings.Cut(rest, "\n\n")
	var lines []string
	for _, line := range strings.Split(block, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// Every command has 2 or 3 examples, a group at least 2, and each example is a command
// line that hevycli accepts.
func TestHelpHasExamplesThatExist(t *testing.T) {
	pages := helpPages(rootCmd)
	require.Greater(t, len(pages), 30)
	for _, page := range pages {
		t.Run(page.CommandPath(), func(t *testing.T) {
			examples := examplesIn(helpText(t, page.CommandPath()))

			assert.GreaterOrEqual(t, len(examples), 2)
			if !page.HasSubCommands() {
				assert.LessOrEqual(t, len(examples), 3)
			}
			for _, example := range examples {
				assertCommandLine(t, example)
				if !page.HasSubCommands() {
					assert.True(t, strings.HasPrefix(example, page.CommandPath()), "%s is no example of %s", example, page.CommandPath())
				}
			}
			assert.NotContains(t, page.Long, "Examples:", "they belong to Example, where --json-help finds them")
		})
	}
}

// jsonNames returns the names of the fields of a request, with those inside it.
func jsonNames(of reflect.Type) []string {
	for of.Kind() == reflect.Pointer || of.Kind() == reflect.Slice {
		of = of.Elem()
	}
	if of.Kind() != reflect.Struct {
		return nil
	}
	var names []string
	for i := range of.NumField() {
		name, _, _ := strings.Cut(of.Field(i).Tag.Get("json"), ",")
		names = append(append(names, name), jsonNames(of.Field(i).Type)...)
	}
	return names
}

// An agent writes the input file from the help alone: every field that hevycli sends is
// described there, with the values that Hevy takes.
func TestHelpDescribesTheInputFile(t *testing.T) {
	setTypes := []string{"normal", "warmup", "failure", "dropset"}
	rpe := "6, 7, 7.5, 8, 8.5, 9, 9.5 or 10"
	tests := []struct {
		command string
		request any
		values  []string
	}{
		{"workout create", api.CreateWorkoutRequest{}, append(setTypes, rpe)},
		{"workout update", api.UpdateWorkoutRequest{}, append(setTypes, rpe)},
		{"routine create", api.CreateRoutineRequest{}, setTypes},
		{"routine update", api.UpdateRoutineRequest{}, setTypes},
		{"exercise create", api.CreateCustomExerciseRequest{}, strings.Fields(
			`weight_reps reps_only bodyweight_reps bodyweight_assisted_reps duration weight_duration
			distance_duration short_distance_weight abdominals shoulders biceps triceps forearms quadriceps
			hamstrings calves glutes abductors adductors lats upper_back traps lower_back chest cardio neck
			full_body other none barbell dumbbell kettlebell machine plate resistance_band suspension`)},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			help := helpText(t, "hevycli "+tt.command)
			_, fields, found := strings.Cut(help, "\nFields:\n")
			require.True(t, found, "no list of fields")

			for i, name := range jsonNames(reflect.TypeOf(tt.request)) {
				if i == 0 {
					continue // the outer key
				}
				assert.Regexp(t, `(?m)^ +`+name+`  +\S`, fields)
			}
			for _, value := range tt.values {
				assert.Regexp(t, `\b`+regexp.QuoteMeta(value)+`\b`, fields)
			}
		})
	}
	assert.NotRegexp(t, `(?m)^ +rpe  `, helpText(t, "hevycli routine create"), "the API refuses it in a routine")
}

// The limits of the API that stop an agent are in the help of the command that meets them.
func TestHelpNamesTheLimitsOfTheAPI(t *testing.T) {
	for command, limits := range map[string][]string{
		"hevycli":                 {"1,000 requests in 5 minutes"},
		"hevycli workout create":  {"1,000 workouts in 24 hours", "cannot delete"},
		"hevycli routine create":  {"40 routines in 5 minutes", "4 routines", "cannot delete"},
		"hevycli routine update":  {"20 routines in 5 minutes"},
		"hevycli folder create":   {"20 folders in 5 minutes", "cannot delete"},
		"hevycli exercise create": {"7 custom exercises", "cannot delete"},
	} {
		help := strings.Join(strings.Fields(helpText(t, command)), " ")
		for _, limit := range limits {
			assert.Contains(t, help, limit, command)
		}
	}
}

// An agent sets its format once, and finds the whole command tree in one call.
func TestRootHelpIsWhereAnAgentStarts(t *testing.T) {
	help := helpText(t, "hevycli")

	assert.Contains(t, help, "HEVYCLI_OUTPUT_FORMAT=json")
	assert.Contains(t, help, "hevycli --json-help")
	assert.Equal(t, help, newCLI(t, defaultURL).start().stdout, "without a command")
}

// jsonHelp is what --json-help prints.
type jsonHelp struct {
	Name, Version, Description string
	Flags                      []jsonHelpFlag
	Examples                   []string
	Commands                   []struct {
		Command, Usage, Summary, Description string
		Arguments                            []string
		Flags                                []jsonHelpFlag
		Examples                             []string
	}
}

type jsonHelpFlag struct {
	Name, Shorthand, Type, Default, Description string
	Required                                    bool
}

func TestJSONHelp(t *testing.T) {
	res := newCLI(t, defaultURL).start("--json-help")

	require.Zero(t, res.exitCode, res.stderr)
	assert.Empty(t, res.stderr)
	assert.NotContains(t, res.stdout, `\u003c`)
	var got jsonHelp
	decoder := json.NewDecoder(strings.NewReader(res.stdout))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&got))
	assert.Equal(t, "hevycli", got.Name)
	assert.Equal(t, "dev", got.Version)
	assert.Contains(t, got.Description, "HEVYCLI_OUTPUT_FORMAT=json")
	assert.GreaterOrEqual(t, len(got.Examples), 2)

	sameFlags := func(set *pflag.FlagSet, flags []jsonHelpFlag, of string) {
		byName := map[string]jsonHelpFlag{}
		for _, flag := range flags {
			byName[flag.Name] = flag
		}
		set.VisitAll(func(want *pflag.Flag) {
			if want.Name == "help" && of != "hevycli" {
				return
			}
			flag, found := byName[want.Name]
			if assert.True(t, found, "%s --%s", of, want.Name) {
				assert.Equal(t, []string{want.Shorthand, want.Value.Type(), want.Usage}, []string{flag.Shorthand, flag.Type, flag.Description})
				if want.DefValue != "" && want.DefValue != "false" {
					assert.Equal(t, want.DefValue, flag.Default, "%s --%s", of, want.Name)
				}
				assert.Equal(t, want.Annotations[cobra.BashCompOneRequiredFlag] != nil, flag.Required, "%s --%s", of, want.Name)
			}
			delete(byName, want.Name)
		})
		assert.Empty(t, byName, of)
	}
	sameFlags(rootCmd.Flags(), got.Flags, "hevycli")

	var listed []string
	for _, command := range got.Commands {
		listed = append(listed, command.Command)
		c, rest, err := rootCmd.Find(strings.Fields(command.Command)[1:])
		require.NoError(t, err)
		require.Empty(t, rest, command.Command)
		assert.Equal(t, c.UseLine(), command.Usage)
		assert.Equal(t, c.Short, command.Summary)
		assert.Equal(t, c.Long, command.Description)
		assert.Equal(t, examplesIn(helpText(t, command.Command)), command.Examples)
		assert.Len(t, command.Arguments, strings.Count(c.Use, "<"))
		sameFlags(c.LocalNonPersistentFlags(), command.Flags, command.Command)
	}
	var want []string
	for _, page := range helpPages(rootCmd) {
		if !page.HasSubCommands() {
			want = append(want, page.CommandPath())
		}
	}
	assert.Equal(t, want, listed, "every command once, and none that was removed")
}

// Help is the same whatever the format, and needs neither a key nor a config file that
// can be read.
func TestJSONHelpNeedsNothing(t *testing.T) {
	want := newCLI(t, defaultURL).start("--json-help")
	require.Zero(t, want.exitCode, want.stderr)
	for _, args := range [][]string{
		{"--json-help", "-o", "table"}, {"-o", "plain", "--json-help"}, {"--json-help", "--quiet"},
		{"--json-help", "--config", "/no/such/file.yaml"}, {"--json-help", "--help"},
	} {
		c := newCLI(t, defaultURL)
		c.env = []string{"HEVYCLI_API_KEY=", "HEVYCLI_OUTPUT_FORMAT=xml"}

		res := c.start(args...)

		assert.Zero(t, res.exitCode, res.stderr)
		assert.Equal(t, want.stdout, res.stdout, args)
	}
	res := newCLI(t, defaultURL).start("--json-help=false")
	assert.Equal(t, helpText(t, "hevycli"), res.stdout)
}

// What the descriptions of the global flags promise.
func TestGlobalFlagsSayWhatTheyDo(t *testing.T) {
	help := helpText(t, "hevycli")

	assert.Regexp(t, `--quiet +leave out the count line, progress and next commands`, help)
	assert.Regexp(t, `--verbose +show times in full, and the build details in version`, help)
}
