package config

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/tui/prompt"
)

var validateKey bool

// The prompts config set shows when it is run without arguments. Tests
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
  api-key          Your Hevy API key
  default-output   Default output format (json, table, plain)
  units            Measurement units (metric, imperial)
  color            Enable/disable colored output (true, false)
  date-format      Date format (Go format string, e.g., "2006-01-02")
  time-format      Time format (Go format string, e.g., "15:04")
  base-url         Hevy API base URL (empty for the default)

A config file with settings that hevycli does not know is left unchanged.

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
	// Locate and load the file before prompting, so a failure does not cost
	// the user the answers they typed.
	cfgPath, err := configFile(cmd)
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

	// Saving would lose these. They also mean that the file may belong to
	// another program, because --config can name any file.
	if len(cfg.UnknownSettings) > 0 {
		err := fmt.Errorf("%s was not changed: it has settings that hevycli does not know and would remove: %s\n\nIf it is a hevycli config, delete them from it first; otherwise name another file with --config",
			cfgPath, strings.Join(cfg.UnknownSettings, ", "))
		if cmdutil.ConfigPath(cmd) != "" {
			return cmdutil.InvalidInput(err)
		}
		return err
	}

	var key, value string

	if len(args) >= 2 {
		key = strings.ToLower(args[0])
		value = args[1]
	} else {
		// Interactive mode - let user select key and enter value
		keyOptions := []prompt.SelectOption{
			{ID: "api-key", Title: "API Key", Description: "Your Hevy API key"},
			{ID: "default-output", Title: "Default Output", Description: "Output format (json, table, plain)"},
			{ID: "units", Title: "Units", Description: "Measurement units (metric, imperial)"},
			{ID: "color", Title: "Color", Description: "Enable/disable colored output"},
			{ID: "date-format", Title: "Date Format", Description: "Date format (Go format string)"},
			{ID: "time-format", Title: "Time Format", Description: "Time format (Go format string)"},
		}

		selected, err := selectPrompt("Select configuration key", keyOptions, "Choose a setting to configure...")
		if err != nil {
			return err
		}
		key = selected.ID

		// Get value based on key type
		switch key {
		case "default-output":
			outputOptions := []prompt.SelectOption{
				{ID: "table", Title: "Table", Description: "Formatted table output (default)"},
				{ID: "json", Title: "JSON", Description: "Raw JSON output"},
				{ID: "plain", Title: "Plain", Description: "Plain text output"},
			}
			selectedOutput, err := selectPrompt("Select output format", outputOptions, "Choose a format...")
			if err != nil {
				return err
			}
			value = selectedOutput.ID

		case "units":
			unitsOptions := []prompt.SelectOption{
				{ID: "metric", Title: "Metric", Description: "Kilograms and kilometers"},
				{ID: "imperial", Title: "Imperial", Description: "Pounds and miles"},
			}
			selectedUnits, err := selectPrompt("Select measurement units", unitsOptions, "Choose units...")
			if err != nil {
				return err
			}
			value = selectedUnits.ID

		case "color":
			colorOptions := []prompt.SelectOption{
				{ID: "true", Title: "Enabled", Description: "Show colored output"},
				{ID: "false", Title: "Disabled", Description: "Plain monochrome output"},
			}
			selectedColor, err := selectPrompt("Enable colored output?", colorOptions, "Choose...")
			if err != nil {
				return err
			}
			value = selectedColor.ID

		default:
			// Text input for other keys
			placeholder := "Enter value..."
			if key == "api-key" {
				placeholder = "Enter your Hevy API key..."
			} else if key == "date-format" {
				placeholder = "e.g., 2006-01-02"
			} else if key == "time-format" {
				placeholder = "e.g., 15:04"
			}

			value, err = textPrompt("Enter "+key, placeholder, "enter to confirm")
			if err != nil {
				return err
			}
		}
	}

	// Map key to config field
	switch key {
	case "api-key", "apikey", "key":
		if validateKey && value != "" {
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
		if value != "" && !isBaseURL(value) {
			return cmdutil.InvalidInputf("invalid base URL: %q (must start with http:// or https://, name a host and, if any, a valid port, and have no spaces, ? or #; empty for the default)", value)
		}
		cfg.API.BaseURL = value

	default:
		return cmdutil.InvalidInputf("unknown configuration key: %s\n\nAvailable keys: api-key, default-output, units, color, date-format, time-format, base-url", key)
	}

	// Save configuration
	if err := config.SaveTo(cfg, cfgPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("Set %s successfully\n", key)
	return nil
}

// isBaseURL reports whether API requests can be sent to value. Request paths
// are appended to it as text, so it cannot have a query or a fragment, or end
// in a space.
func isBaseURL(value string) bool {
	if strings.ContainsAny(value, "?#") || strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return false
	}
	if port := u.Port(); port != "" {
		_, err = strconv.ParseUint(port, 10, 16)
	}
	return err == nil
}
