package config

import (
	"fmt"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

var showSecrets bool

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration",
	Long: `Display the current hevycli configuration values.

By default, sensitive values like the API key are masked.
Use --show-secrets to reveal them.

The output is YAML, or JSON with --output json.`,
	Example: `  hevycli config show                         # As YAML, with the API key masked
  hevycli config show -o json                 # As JSON
  hevycli config show --config <config.yaml>  # Of another config file`,
	RunE: runShow,
}

func init() {
	showCmd.Flags().BoolVar(&showSecrets, "show-secrets", false,
		"show sensitive values like API key")
}

func runShow(cmd *cobra.Command, args []string) error {
	cfg, err := cmdutil.LoadConfig(cmd)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create a copy for display
	displayCfg := *cfg

	// Mask API key unless --show-secrets is used
	if !showSecrets && displayCfg.API.Key != "" {
		keyLen := len(displayCfg.API.Key)
		if keyLen > 4 {
			displayCfg.API.Key = "***" + displayCfg.API.Key[keyLen-4:]
		} else {
			displayCfg.API.Key = "****"
		}
	}

	if printer := cmdutil.NewPrinter(cmd, cfg); printer.Structured() {
		return printer.Print(newConfigJSON(cmd, displayCfg))
	}

	out, err := yaml.Marshal(displayCfg)
	if err != nil {
		return fmt.Errorf("failed to format config: %w", err)
	}

	if path, err := configFile(cmd); err == nil {
		output.Printf("# Configuration file: %s\n", path)
	} else {
		output.Printf("# Configuration file: none (%v)\n", err)
	}
	output.Println()
	output.Printf("%s", out)

	return nil
}

// configJSON is what config show prints as JSON and axi. The settings have the same
// names as in the config file.
type configJSON struct {
	ConfigFile *string     `json:"config_file"` // null without a home directory
	API        apiJSON     `json:"api"`
	Display    displayJSON `json:"display"`
}

type apiJSON struct {
	Key     string `json:"key"`
	BaseURL string `json:"base_url"`
}

type displayJSON struct {
	OutputFormat string `json:"output_format"`
	Color        bool   `json:"color"`
	Units        string `json:"units"`
	DateFormat   string `json:"date_format"`
	TimeFormat   string `json:"time_format"`
}

func newConfigJSON(cmd *cobra.Command, cfg config.Config) configJSON {
	out := configJSON{
		API:     apiJSON(cfg.API),
		Display: displayJSON(cfg.Display),
	}
	if path, err := configFile(cmd); err == nil {
		out.ConfigFile = &path
	}
	return out
}
