package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/obay/hevycli/cmd/completion"
	"github.com/obay/hevycli/cmd/config"
	"github.com/obay/hevycli/cmd/exercise"
	"github.com/obay/hevycli/cmd/folder"
	"github.com/obay/hevycli/cmd/routine"
	"github.com/obay/hevycli/cmd/stats"
	"github.com/obay/hevycli/cmd/workout"
	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	internalConfig "github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/toon"
)

var (
	// Build-time variables (set by goreleaser)
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"

	// Global flags
	cfgFile   string
	outputFmt outputFlag
	noColor   bool
	quiet     bool
	verbose   bool

	// Global state
	cfg       *internalConfig.Config
	formatter output.Formatter
	started   bool // the RunE of the chosen command was called
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "hevycli",
	Short: "CLI for the Hevy fitness tracking platform",
	Long: `hevycli is a command-line interface for the Hevy fitness tracking platform.

It provides both human-friendly and machine-readable interfaces for managing
workouts, routines, and exercise data. Designed for power users, developers,
and AI agents that need structured access to fitness data.

People get tables and text. For an agent or a script, set the format once:
  export HEVYCLI_OUTPUT_FORMAT=json
or give -o json to each command. "hevycli --json-help" prints the help of every command
in one call, as JSON. It starts with the list of commands. With --json-help after it, each
command or group prints its own help alone.

In JSON, lists, creates and errors end with the commands that can follow, in the field
"help". People see them after creates and errors. --quiet leaves them out, except of
errors.

A field that has no value is left out.

The Hevy API takes 1,000 requests in 5 minutes per IP address.

Get your API key at: https://hevy.com/settings?developer
(Requires Hevy Pro subscription)`,
	Example: `  hevycli config set api-key <key>         # Save your API key
  hevycli workout list --limit 1           # Your last workout
  hevycli exercise search "incline press"  # Find an exercise and its ID`,
	PersistentPreRunE: initializeApp,
	SilenceUsage:      true,
	SilenceErrors:     true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	cmd, err := rootCmd.ExecuteC()
	if err == nil {
		err = errJSONHelp
	}
	if failed := output.WriteError(); failed != nil && (err == nil || !started) {
		err = failed // not started: help or --version, for which cobra returns the bare error
	} else if err != nil && !started {
		// cobra or an Args check refused the command line.
		err = cmdutil.InvalidInput(err)
	}
	if err != nil {
		code := exitCode(err)
		next := nextSteps(cmd, err, started)
		// Format error based on output format
		if formatter != nil {
			output.PrintError(formatter, err, next...)
		} else if format := requestedFormat(cmd, os.Args[1:]); format.Structured() {
			output.PrintError(output.NewFormatter(output.Options{Format: format}), err, next...)
		} else {
			fmt.Fprintln(os.Stderr, "Error:", err)
			if format != output.FormatPlain {
				_, _ = fmt.Fprint(os.Stderr, output.NextSteps(next))
			}
		}
		os.Exit(code)
	}
}

// requestedFormat returns the output format args ask for, or else the
// configured one, for an error raised before initializeApp ran. cobra stops
// parsing at the first bad flag, so an --output after it was never read. This
// reads args again with the flags of cmd, the command that failed, accepting
// unknown flags and any value.
func requestedFormat(cmd *cobra.Command, args []string) output.FormatType {
	lenient := pflag.NewFlagSet("", pflag.ContinueOnError)
	lenient.ParseErrorsWhitelist.UnknownFlags = true
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		lenient.StringP(f.Name, f.Shorthand, "", "")
		lenient.Lookup(f.Name).NoOptDefVal = f.NoOptDefVal
	})
	_ = lenient.Parse(args) // what was read before an error still counts

	if lenient.Changed("output") {
		format, _ := lenient.GetString("output")
		return output.FormatType(format)
	}
	path, _ := lenient.GetString("config")
	loaded, err := internalConfig.Load(path)
	if err != nil {
		loaded = internalConfig.DefaultConfig()
	}
	return output.FormatType(loaded.Display.OutputFormat)
}

// exitCode returns the process exit code for err: the code mapped from the
// first *api.APIError in err's chain, or api.ExitGeneralError otherwise.
// Commands wrap API errors with %w, so a type assertion is not enough.
func exitCode(err error) int {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ExitCode()
	}
	return api.ExitGeneralError
}

func init() {
	// Global persistent flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default is $HOME/.hevycli/config.yaml)")
	rootCmd.PersistentFlags().VarP(&outputFmt, "output", "o",
		"output format: json, table, plain (default: table)")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false,
		"disable colored output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false,
		"leave out the count line, progress and next commands")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
		"show times in full, and the build details in version")

	// Add subcommands
	rootCmd.AddCommand(config.Cmd)
	rootCmd.AddCommand(workout.Cmd)
	rootCmd.AddCommand(routine.Cmd)
	rootCmd.AddCommand(exercise.Cmd)
	rootCmd.AddCommand(folder.Cmd)
	rootCmd.AddCommand(stats.Cmd)
	rootCmd.AddCommand(completion.Cmd)
	rootCmd.AddCommand(versionCmd)

	rootCmd.SetOut(output.Stdout) // for help and --version

	rejectUnknownSubcommands(rootCmd)
	rejectUnknownHelpTopics(rootCmd)
	rejectExtraArgs(rootCmd)
	defineHelpFlags(rootCmd)
	defineVersionFlag(rootCmd)
	reportHelpErrorOnce(rootCmd)
	defineJSONHelpFlags(rootCmd)
	hideOutputValueInUsage(rootCmd)
	recordStart(rootCmd)
}

// reportHelpErrorOnce makes help write its whole text at once, and leaves it to Execute to
// report that it could not be written. cobra writes it in pieces and prints the error too.
func reportHelpErrorOnce(root *cobra.Command) {
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		out := root.OutOrStdout()
		var text bytes.Buffer
		root.SetOut(&text)
		help(cmd, args)
		root.SetOut(out)
		_, _ = out.Write(text.Bytes())
	})
}

// defineHelpFlags defines --help on c and every command below it. cobra
// defines it only on the command it has found, and while it searches it takes
// the word after an undefined --help as its value: "--help -o json" then
// failed on an unknown command "json".
func defineHelpFlags(c *cobra.Command) {
	c.InitDefaultHelpFlag()
	for _, sub := range c.Commands() {
		defineHelpFlags(sub)
	}
}

// recordStart makes every command below root set started when its RunE is
// called. cobra checks required flags and flag groups after
// PersistentPreRunE, so only RunE itself marks the end of those checks.
func recordStart(root *cobra.Command) {
	for _, c := range root.Commands() {
		if run := c.RunE; run != nil {
			c.RunE = func(cmd *cobra.Command, args []string) error {
				started = true
				return run(cmd, args)
			}
		}
		recordStart(c)
	}
}

// defineVersionFlag makes "--version" on root print what the version command
// prints. Like --help, the flag is defined here and not left to cobra, which
// would take the word after it as its value while it searches for the command.
func defineVersionFlag(root *cobra.Command) {
	root.Version = Version
	cobra.AddTemplateFunc("versionText", versionText)
	root.SetVersionTemplate("{{versionText}}")
	root.InitDefaultVersionFlag()
}

// rejectUnknownSubcommands makes every command group below root fail on an
// unknown subcommand, such as the removed "workout delete". Without this,
// cobra prints the group's help and exits 0 for a group that has no Run, so
// a script would read the typo or removed command as a success.
func rejectUnknownSubcommands(root *cobra.Command) {
	for _, c := range root.Commands() {
		if c.HasSubCommands() && !c.Runnable() {
			c.Args = cobra.NoArgs
			c.RunE = func(cmd *cobra.Command, args []string) error {
				return cmd.Help()
			}
		}
		rejectUnknownSubcommands(c)
	}
}

// rejectUnknownHelpTopics makes "help" fail on a command that does not exist.
// Without this, cobra prints the usage of root, or the help of the group the
// command was looked for in, and exits 0. Arguments after a command without
// subcommands, as in "help completion bash", still print that command's help.
func rejectUnknownHelpTopics(root *cobra.Command) {
	root.InitDefaultHelpCmd() // cobra would only add it in Execute
	help, _, err := root.Find([]string{"help"})
	cobra.CheckErr(err)
	help.Args = func(_ *cobra.Command, args []string) error {
		found, rest, err := root.Find(args)
		if err != nil {
			return err
		}
		if found.HasSubCommands() {
			return cobra.NoArgs(found, rest)
		}
		return nil
	}
}

// rejectExtraArgs makes every command below root that sets no Args validator
// fail when it is given an argument. Without this, cobra ignores the argument,
// so "workout list 2026-12-01", with --since forgotten, would list everything.
// A command that takes arguments must therefore set Args.
func rejectExtraArgs(root *cobra.Command) {
	for _, c := range root.Commands() {
		if c.Args == nil {
			c.Args = noArgs
		}
		rejectExtraArgs(c)
	}
}

// noArgs is cobra.NoArgs with an error that fits a command without
// subcommands: cobra's calls the argument an unknown command.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unexpected argument %q: %q takes no arguments", args[0], cmd.CommandPath())
	}
	return nil
}

// initializeApp loads configuration and sets up the formatter
func initializeApp(cmd *cobra.Command, args []string) error {
	// An empty value, such as --config "$UNSET", must not fall back to the
	// default file and its account.
	if cfgFile == "" && cmd.Flags().Changed("config") {
		return errors.New("--config is empty: give it the path of a config file")
	}

	// Load configuration
	var err error
	cfg, err = internalConfig.Load(cfgFile)
	if err != nil {
		// Use defaults if config doesn't exist
		cfg = internalConfig.DefaultConfig()
	}

	// Override config with flags
	if cmd.Flags().Changed("output") {
		cfg.Display.OutputFormat = outputFmt.String()
	} else {
		if usesOutputFormat(cmd) {
			if err := cfg.ValidateOutputFormat(); err != nil {
				return err
			}
		}
		if outputFmt == "" {
			outputFmt = outputFlag(cfg.Display.OutputFormat)
		}
	}

	if cmd.Flags().Changed("no-color") {
		cfg.Display.Color = !noColor
	}

	// Check HEVYCLI_NO_COLOR environment variable
	if os.Getenv("HEVYCLI_NO_COLOR") != "" {
		cfg.Display.Color = false
		noColor = true
	}

	// Check NO_COLOR environment variable (standard)
	if os.Getenv("NO_COLOR") != "" {
		cfg.Display.Color = false
		noColor = true
	}

	// Initialize formatter
	formatter = output.NewFormatter(output.Options{
		Format:  output.FormatType(cfg.Display.OutputFormat),
		NoColor: !cfg.Display.Color,
		Quiet:   quiet,
		Verbose: verbose,
	})

	return nil
}

// usesOutputFormat reports whether an unknown configured output format must
// stop cmd. It must not stop config set, which can repair the value, or the
// commands that never use it: a shell runs completion at startup and
// __complete on every Tab, and a command group only prints its help.
func usesOutputFormat(cmd *cobra.Command) bool {
	if cmd.HasSubCommands() {
		return false
	}
	switch cmd.CommandPath() {
	case "hevycli config set", "hevycli help", "hevycli version",
		"hevycli completion", "hevycli " + cobra.ShellCompRequestCmd:
		return false
	}
	return true
}

// GetConfig returns the current configuration
func GetConfig() *internalConfig.Config {
	return cfg
}

// GetFormatter returns the current formatter
func GetFormatter() output.Formatter {
	return formatter
}

// version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Long:  "Print the version number of hevycli.",
	Example: `  hevycli version            # Version number
  hevycli version --verbose  # With the commit and the build time`,
	Run: func(cmd *cobra.Command, args []string) {
		output.Printf("%s", versionText())
	},
}

// versionText returns what the version command and --version print.
func versionText() string {
	if toon.On { // as JSON it is new, and comes with axi
		if format := requestedFormat(rootCmd, os.Args[1:]); format.Structured() {
			text, err := output.NewFormatter(output.Options{Format: format}).Format(struct {
				Version string `json:"version"`
				Commit  string `json:"commit"`
				Built   string `json:"built"`
			}{Version, Commit, Date})
			cobra.CheckErr(err) // three texts fit every format
			return text + "\n"
		}
	}
	text := fmt.Sprintf("hevycli %s\n", Version)
	if verbose {
		text += fmt.Sprintf("  commit: %s\n  built:  %s\n", Commit, Date)
	}
	return text
}
