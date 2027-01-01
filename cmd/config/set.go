package config

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
	"github.com/obay/hevycli/internal/toon"
)

var validateKey bool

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

A config file with settings that hevycli does not know, or with more
than one YAML document, is left unchanged.`,
	Example: `  hevycli config set api-key <key>        # Save your API key, after trying it
  hevycli config set units imperial       # Show weights in pounds
  hevycli config set default-output json  # Print JSON without -o`,
	Args: cmdutil.RequireArgs(2, "<key> <value>"),
	RunE: runSet,
}

func init() {
	setCmd.Flags().BoolVar(&validateKey, "validate", true,
		"validate API key before saving (for api-key only)")
}

func runSet(cmd *cobra.Command, args []string) error {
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

	key, value := strings.ToLower(args[0]), args[1]

	// The format of the answer can come from the environment, which cfg is without.
	settings, err := config.Load(cmdutil.ConfigPath(cmd))
	if err != nil {
		settings = cfg
	}
	printer := cmdutil.NewPrinter(cmd, settings)
	structured := printer.Structured() && toon.On // as JSON it is new, and comes with axi
	result := setResult{Set: key}

	// Map key to config field
	switch key {
	case "api-key", "apikey", "key":
		if validateKey && value != "" {
			if err := cmdutil.CheckBaseURL(cmd, cfg); err != nil {
				return err
			}
			if !structured {
				output.Printf("Validating API key... ")
			}
			client := api.NewClient(value, api.WithBaseURL(cfg.GetBaseURL()))
			if err := client.ValidateAuth(); err != nil {
				if !structured {
					output.Println("FAILED")
				}
				return keyCheckError(err)
			}
			if !structured {
				output.Println("OK")
			}
			result.Validated = true
		}
		cfg.API.Key = value

	case "default-output", "output-format", "output":
		value = strings.ToLower(value)
		if !output.FormatType(value).Known() {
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

	if structured {
		_ = printer.Print(result) // only writing it can fail
	} else {
		output.Printf("Set %s successfully\n", key)
	}
	if err := output.WriteError(); err != nil {
		return fmt.Errorf("the setting was saved. Only %w", err)
	}
	return nil
}

// setResult is what config set prints as JSON and axi. It never holds the value, which
// can be the API key.
type setResult struct {
	Set       string `json:"set"`
	Validated bool   `json:"validated,omitempty"` // the key was tried at the API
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

func unknownKeyError(key string) error {
	return cmdutil.InvalidInputf("unknown configuration key: %s\n\nAvailable keys: api-key, default-output, units, color, date-format, time-format, base-url", key)
}
