package cmdutil

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// RequireArgs returns an Args validator that allows missing args for interactive mode
// When args are missing and we're in an interactive terminal, it returns nil
// so the command can handle interactive input in RunE. Otherwise the error names
// the missing arguments; it prints no help, which would bury the error and put
// text on stdout where a script expects data.
func RequireArgs(n int, argNames string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) < n {
			// If running in interactive terminal, allow the command to handle it
			if IsInteractive() {
				return nil
			}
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

// IsInteractive returns true if stdin is a terminal (interactive mode)
func IsInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// NeedsMissingArg returns true if we need to prompt for a missing argument
func NeedsMissingArg(args []string, required int) bool {
	return len(args) < required && IsInteractive()
}

// ConfigPath returns the value of the global --config flag, or "" when it is
// unset, so every command loads the same account's config file.
func ConfigPath(cmd *cobra.Command) string {
	path, _ := cmd.Flags().GetString("config")
	return path
}
