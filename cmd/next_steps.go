package cmd

import (
	"errors"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

// reads are the commands that find the records of a kind again: one that was not found,
// and all of them, after a create that may have been saved.
var reads = map[string]struct {
	find string
	args []string
	all  string
}{
	"workout":  {find: "workout list", all: "workout list --all"},
	"routine":  {find: "routine list", all: "routine list --all"},
	"folder":   {find: "folder list", all: "folder list --all"},
	"exercise": {find: "exercise search", args: []string{"<query>"}, all: "exercise list --custom"},
}

// nextSteps returns the commands that help after err, the error of cmd. They follow from
// its code, unless the error has its own. started says that cmd had begun its work, so its
// flags and arguments are known.
func nextSteps(cmd *cobra.Command, err error, started bool) []string {
	var own interface{ Next() []string }
	if errors.As(err, &own) {
		return own.Next()
	}

	path := strings.TrimPrefix(cmd.CommandPath(), "hevycli ")
	kind, verb, _ := strings.Cut(path, " ")
	write := verb == "create" || verb == "update"
	code := output.ErrorCode(err)
	if !started {
		code = "INVALID_INPUT"
	}

	var apiErr *api.APIError
	errors.As(err, &apiErr)
	var notTOON *output.NotTOONError

	switch {
	case code == "INVALID_API_KEY" && path != "config set" && os.Getenv("HEVYCLI_API_KEY") != "":
		return []string{cmdutil.Step(cmd, "config show", nil)} // the variable wins over the file
	case code == "INVALID_API_KEY",
		path == "config set" && apiErr != nil: // what was given is the key, which is never printed
		return []string{cmdutil.Step(cmd, "config set", []string{"api-key", "<key>"})}
	case code == "INVALID_INPUT":
	case errors.As(err, &notTOON):
		_ = cmd.Flags().Set("output", string(output.FormatJSON))
		return []string{cmdutil.SameCommand(cmd)}
	case cmdutil.PagesChanged(err):
		return []string{cmdutil.SameCommand(cmd)}
	case apiErr == nil:
	case code == "NOT_FOUND" && path == "routine create": // the folder
		return []string{cmdutil.Step(cmd, "folder list", nil)}
	case code == "NOT_FOUND" && (verb == "get" || verb == "update"):
		return []string{cmdutil.Step(cmd, reads[kind].find, reads[kind].args)}
	case code == "FORBIDDEN" && write: // a limit of the account: see what it has
		return []string{cmdutil.Step(cmd, strings.TrimSuffix(reads[kind].all, " --all"), nil)}
	case code == "REDIRECTED", !write && (code == "NOT_FOUND" || code == "FORBIDDEN"): // the address or the account
		return []string{cmdutil.Step(cmd, "config show", nil)}
	case apiErr.Refused, code == "NOT_FOUND": // the same again is refused again
	case apiErr.MayBeSaved && verb == "update":
		return []string{cmdutil.Step(cmd, kind+" get", []string{cmdutil.Quote(cmd.Flags().Arg(0))})}
	case apiErr.MayBeSaved:
		return []string{cmdutil.Step(cmd, reads[kind].all, nil)}
	default: // nothing was saved, and the next try can succeed
		return []string{cmdutil.SameCommand(cmd)}
	}

	if cmd.Short == "Removed" || path == "help" {
		cmd = cmd.Parent() // its help has the commands that there are
	}
	return []string{cmd.CommandPath() + " --help"}
}
