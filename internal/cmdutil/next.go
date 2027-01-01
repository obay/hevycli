package cmdutil

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Step returns a command that a person or an agent can run next, such as
//
//	hevycli workout list --page 2 -o json
//
// command is its name without hevycli. An argument is a placeholder such as <workout-id>,
// or a value that went through Quote. flags come from Given or are written out. -o and
// --config are repeated from cmd, so that the next command uses the same format and
// account.
func Step(cmd *cobra.Command, command string, args []string, flags ...string) string {
	words := []string{"hevycli", command}
	flags = append(flags, Given(cmd, "output", "config")...)
	dashed := false
	for _, arg := range args {
		dashed = dashed || strings.HasPrefix(strings.TrimPrefix(arg, "'"), "-")
	}
	if dashed { // or it would be taken for a flag
		words = append(append(words, flags...), "--")
		flags = nil
	}
	return strings.Join(append(append(words, args...), flags...), " ")
}

// Given returns the flags of these names that were given to cmd, with their values.
func Given(cmd *cobra.Command, names ...string) []string {
	var given []string
	for _, name := range names {
		flag := cmd.Flags().Lookup(name)
		switch {
		case flag == nil || !flag.Changed:
		case name == "output":
			given = append(given, "-o "+Quote(flag.Value.String()))
		case flag.NoOptDefVal == "":
			given = append(given, "--"+name+" "+Quote(flag.Value.String()))
		case flag.Value.String() == flag.NoOptDefVal:
			given = append(given, "--"+name)
		default:
			given = append(given, "--"+name+"="+Quote(flag.Value.String()))
		}
	}
	return given
}

// SameCommand returns the command line that cmd was given, for an error that may be gone
// at the next try.
func SameCommand(cmd *cobra.Command) string {
	var names []string
	cmd.LocalNonPersistentFlags().VisitAll(func(flag *pflag.Flag) { names = append(names, flag.Name) })
	var args []string
	for _, arg := range cmd.Flags().Args() {
		args = append(args, Quote(arg))
	}
	return Step(cmd, strings.TrimPrefix(cmd.CommandPath(), "hevycli "), args, Given(cmd, names...)...)
}

// NextPage returns the step to the page after page, or none when it was the last one.
// filters are the flags that the command repeats.
func NextPage(cmd *cobra.Command, command string, page, pageCount int, filters ...string) []string {
	if page >= pageCount {
		return nil
	}
	return []string{Step(cmd, command, nil, append(filters, fmt.Sprintf("--page %d", page+1))...)}
}

// A leading = is not plain: zsh replaces =ls with the path of ls.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./:@%+,-][A-Za-z0-9_./:@%+,=-]*$`)

// Quote returns value as one word of a command line for a POSIX shell or zsh.
func Quote(value string) string {
	if plainWord.MatchString(value) {
		return value
	}
	return shellQuote(value)
}

// nextError is an error that knows the next commands to run.
type nextError struct {
	error
	steps []string
}

func (e nextError) Unwrap() error { return e.error }

// Next returns the next commands to run.
func (e nextError) Next() []string { return e.steps }

// WithNext returns err with the next commands to run. Without it, they follow from the
// command and the code of the error: see nextSteps in cmd.
func WithNext(err error, steps ...string) error { return nextError{err, steps} }
