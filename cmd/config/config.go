package config

import (
	"fmt"
	"os"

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
(HEVYCLI_*) or command-line flags.`,
	Example: `  hevycli config set api-key <key>  # Set your API key
  hevycli config show               # Display current configuration`,
}

func init() {
	Cmd.AddCommand(showCmd)
	Cmd.AddCommand(setCmd)
	Cmd.AddCommand(cmdutil.RemovedCommand("init",
		"save your API key with 'hevycli config set api-key <key>', or set HEVYCLI_API_KEY"))
}

// configFile returns the config file the command works on: the global
// --config flag, or the default path when it is unset.
func configFile(cmd *cobra.Command) (string, error) {
	if path := cmdutil.ConfigPath(cmd); path != "" {
		return path, nil
	}
	return config.ConfigPath()
}

// writableConfigFile is configFile for a command that saves settings. It
// refuses a pipe, such as --config <(op inject ...): what is written into one
// is lost, and on Linux writing succeeds, so nobody would notice.
func writableConfigFile(cmd *cobra.Command) (string, error) {
	path, err := configFile(cmd)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(path); err == nil && info.Mode()&os.ModeNamedPipe != 0 {
		err := fmt.Errorf("%s is a pipe, so settings cannot be saved in it: name a file with --config", path)
		if cmdutil.ConfigPath(cmd) != "" {
			return "", cmdutil.InvalidInput(err)
		}
		return "", err
	}
	return path, nil
}
