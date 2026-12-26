package config

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/tui/prompt"
)

var validateKey bool

// The prompts config set shows for a missing key or value. Tests
// replace them, because the real ones need a terminal.
var (
	selectPrompt = prompt.Select
	textPrompt   = prompt.TextInput
)

var setCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a configuration value.

Available keys:
  api-key          Your Hevy API key ("" removes the saved key)
  default-output   Default output format (json, table, plain)
  units            Measurement units (metric, imperial)
  color            Enable/disable colored output (true, false)
  date-format      Date format (Go format string, e.g., "2006-01-02"; "" for the default)
  time-format      Time format (Go format string, e.g., "15:04"; "" for the default)
  base-url         Hevy API base URL (empty for the default)

In a terminal, hevycli asks for the key or value that you leave out.

A config file with settings that hevycli does not know, or with more
than one YAML document, is left unchanged.

Examples:
  hevycli config set api-key your-api-key-here
  hevycli config set units imperial
  hevycli config set default-output json
  hevycli config set color false`,
	Args: cmdutil.RequireArgs(2, "<key> <value>"),
	RunE: runSet,
}

func init() {
	setCmd.Flags().BoolVar(&validateKey, "validate", true,
		"validate API key before saving (for api-key only)")
}

func runSet(cmd *cobra.Command, args []string) error {
	// Locate, load and check the file before prompting, so a failure does not
	// cost the user the answers they typed.
	cfgPath, err := writableConfigFile(cmd)
	if err != nil {
		return err
	}

	// Load the file without the environment, whose values must not be saved. A
	// missing file gives the defaults. A file that does not load is left alone,
	// not replaced.
	cfg, err := cmdutil.LoadConfigFile(cmd)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := checkNothingLost(cfg, cfgPath); err != nil {
		if cmdutil.ConfigPath(cmd) != "" {
			return cmdutil.InvalidInput(err)
		}
		return err
	}

	if len(args) < 2 {
		if err := config.CheckWritable(cfgPath); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
	}

	var key, value string

	if len(args) > 0 {
		key = strings.ToLower(args[0])
	} else {
		key, err = askKey()
		if err != nil {
			return err
		}
	}

	if len(args) > 1 {
		value = args[1]
	} else {
		value, err = askValue(key)
		if err != nil {
			return err
		}
	}

	// Map key to config field
	switch key {
	case "api-key", "apikey", "key":
		if validateKey && value != "" {
			if err := cmdutil.CheckBaseURL(cmd, cfg); err != nil {
				return err
			}
			fmt.Print("Validating API key... ")
			client := api.NewClient(value, api.WithBaseURL(cfg.GetBaseURL()))
			if err := client.ValidateAuth(); err != nil {
				fmt.Println("FAILED")
				return keyCheckError(err)
			}
			fmt.Println("OK")
		}
		cfg.API.Key = value

	case "default-output", "output-format", "output":
		value = strings.ToLower(value)
		if value != "json" && value != "table" && value != "plain" {
			return cmdutil.InvalidInputf("invalid output format: %s (must be json, table, or plain)", value)
		}
		cfg.Display.OutputFormat = value

	case "units":
		value = strings.ToLower(value)
		if value != "metric" && value != "imperial" {
			return cmdutil.InvalidInputf("invalid units: %s (must be metric or imperial)", value)
		}
		cfg.Display.Units = value

	case "color":
		switch strings.ToLower(value) {
		case "true", "1", "yes", "on":
			cfg.Display.Color = true
		case "false", "0", "no", "off":
			cfg.Display.Color = false
		default:
			return cmdutil.InvalidInputf("invalid color: %q (must be true or false)", value)
		}

	case "date-format":
		cfg.Display.DateFormat = value

	case "time-format":
		cfg.Display.TimeFormat = value

	case "base-url", "baseurl":
		if value != "" && !config.IsBaseURL(value) {
			return cmdutil.InvalidInputf("invalid base URL: %q (%s; empty for the default)", value, config.BaseURLRule)
		}
		cfg.API.BaseURL = value

	default:
		return unknownKeyError(key)
	}

	// Save configuration
	if err := config.SaveTo(cfg, cfgPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("Set %s successfully\n", key)
	return nil
}

// checkNothingLost returns an error if saving cfg would remove something from
// the file at path that hevycli does not read. Such a file may belong to another
// program, because --config can name any file.
func checkNothingLost(cfg *config.Config, path string) error {
	if cfg.MultipleDocuments {
		return fmt.Errorf("%s was not changed: it has more than one YAML document, and hevycli reads only the first and would remove the others\n\nIf it is a hevycli config, delete the others from it first; otherwise name another file with --config", path)
	}
	if len(cfg.UnknownSettings) > 0 {
		return fmt.Errorf("%s was not changed: it has settings that hevycli does not know and would remove: %s\n\nIf it is a hevycli config, delete them from it first; otherwise name another file with --config",
			path, strings.Join(cfg.UnknownSettings, ", "))
	}
	return nil
}

// askKey lets the user pick the setting to change.
func askKey() (string, error) {
	selected, err := selectPrompt("Select configuration key", []prompt.SelectOption{
		{ID: "api-key", Title: "API Key", Description: "Your Hevy API key"},
		{ID: "default-output", Title: "Default Output", Description: "Output format (json, table, plain)"},
		{ID: "units", Title: "Units", Description: "Measurement units (metric, imperial)"},
		{ID: "color", Title: "Color", Description: "Enable/disable colored output"},
		{ID: "date-format", Title: "Date Format", Description: "Date format (Go format string)"},
		{ID: "time-format", Title: "Time Format", Description: "Time format (Go format string)"},
		{ID: "base-url", Title: "Base URL", Description: "Hevy API base URL (empty for the default)"},
	}, "Choose a setting to configure...")
	if err != nil {
		return "", err
	}
	return selected.ID, nil
}

// askValue asks for the value of key, which can be any name that config set
// accepts. An unknown key is an error before anything is asked.
func askValue(key string) (string, error) {
	var title, help string
	var options []prompt.SelectOption

	switch key {
	case "default-output", "output-format", "output":
		title, help = "Select output format", "Choose a format..."
		options = []prompt.SelectOption{
			{ID: "table", Title: "Table", Description: "Formatted table output (default)"},
			{ID: "json", Title: "JSON", Description: "Raw JSON output"},
			{ID: "plain", Title: "Plain", Description: "Plain text output"},
		}

	case "units":
		title, help = "Select measurement units", "Choose units..."
		options = []prompt.SelectOption{
			{ID: "metric", Title: "Metric", Description: "Kilograms and kilometers"},
			{ID: "imperial", Title: "Imperial", Description: "Pounds and miles"},
		}

	case "color":
		title, help = "Enable colored output?", "Choose..."
		options = []prompt.SelectOption{
			{ID: "true", Title: "Enabled", Description: "Show colored output"},
			{ID: "false", Title: "Disabled", Description: "Plain monochrome output"},
		}

	case "api-key", "apikey", "key":
		return askNonEmpty("api-key", "Enter your Hevy API key...")

	case "date-format":
		return askNonEmpty("date-format", "e.g., 2006-01-02")

	case "time-format":
		return askNonEmpty("time-format", "e.g., 15:04")

	case "base-url", "baseurl":
		return textPrompt("Enter base-url", "empty for the default", "enter to confirm")

	default:
		return "", unknownKeyError(key)
	}

	selected, err := selectPrompt(title, options, help)
	if err != nil {
		return "", err
	}
	return selected.ID, nil
}

// askNonEmpty asks for a typed value for key. An empty answer is an error, so
// that Enter at an empty prompt does not erase the saved value.
func askNonEmpty(key, placeholder string) (string, error) {
	value, err := textPrompt("Enter "+key, placeholder, "enter to confirm")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(value) == "" {
		return "", cmdutil.InvalidInputf("no value entered for %s; nothing was changed", key)
	}
	return value, nil
}

func unknownKeyError(key string) error {
	return cmdutil.InvalidInputf("unknown configuration key: %s\n\nAvailable keys: api-key, default-output, units, color, date-format, time-format, base-url", key)
}
