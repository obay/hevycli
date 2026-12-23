package config

import (
	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
)

// Cmd is the config command
var Cmd = &cobra.Command{
	Use:   "config",
	Short: "Manage hevycli configuration",
	Long: `View and modify hevycli configuration settings.

Configuration is stored in ~/.hevycli/config.yaml, or in the file that
--config names, and can be overridden by environment variables
(HEVYCLI_*) or command-line flags.

Examples:
  hevycli config init          # Interactive setup
  hevycli config show          # Display current configuration
  hevycli config set api-key   # Set your API key`,
}

func init() {
	Cmd.AddCommand(initCmd)
	Cmd.AddCommand(showCmd)
	Cmd.AddCommand(setCmd)
}

// configFile returns the config file the command works on: the global
// --config flag, or the default path when it is unset.
func configFile(cmd *cobra.Command) (string, error) {
	if path := cmdutil.ConfigPath(cmd); path != "" {
		return path, nil
	}
	return config.ConfigPath()
}
