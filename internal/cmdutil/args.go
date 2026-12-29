package cmdutil

import (
	"fmt"

	"github.com/spf13/cobra"
)

// RequireArgs returns an Args validator that takes exactly n arguments. The error
// names the missing arguments; it prints no help, which would bury the error and
// put text on stdout where a script expects data.
func RequireArgs(n int, argNames string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) < n {
			if n == 1 {
				return fmt.Errorf("missing required argument: %s", argNames)
			}
			return fmt.Errorf("missing required arguments: %s", argNames)
		}
		if len(args) > n {
			return fmt.Errorf("too many arguments provided")
		}
		return nil
	}
}

// ConfigPath returns the value of the global --config flag, or "" when it is
// unset, so every command loads the same account's config file.
func ConfigPath(cmd *cobra.Command) string {
	path, _ := cmd.Flags().GetString("config")
	return path
}
