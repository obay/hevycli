package cmdutil

import (
	"github.com/spf13/cobra"
)

// RemovedCommand stands in for a command that hevycli no longer has. Whatever
// it is given, it fails with an error that says so and says what to do instead:
// scripts and instructions written earlier can still name the command. Help does
// not list it.
func RemovedCommand(name, instead string, aliases ...string) *cobra.Command {
	refuse := func(cmd *cobra.Command, _ []string) error {
		return InvalidInputf("%s was removed: %s", cmd.CommandPath(), instead)
	}
	return &cobra.Command{
		Use:     name,
		Aliases: aliases,
		Short:   "Removed",
		Long:    "This command was removed: " + instead,
		Hidden:  true,
		// Its old flags are not mistakes of their own.
		FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
		// Args runs before the settings are loaded, so they cannot fail first.
		Args: refuse,
		RunE: refuse, // makes cobra check Args
	}
}
