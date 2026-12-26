package cmdutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/config"
)

// LoadConfig loads the config file that cmd uses (see ConfigPath). A file that
// --config names must exist; the default file need not. When the file holds
// the API key and other users can read it, LoadConfig says so on stderr, with
// the command that fixes it, unless --quiet is set.
func LoadConfig(cmd *cobra.Command) (*config.Config, error) {
	path := ConfigPath(cmd)
	if path != "" {
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			return nil, InvalidInputf("the --config file does not exist: %s", path)
		}
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); cfg.ExposedFile != "" && !quiet {
		fmt.Fprintf(cmd.ErrOrStderr(),
			"Warning: other users on this computer may be able to read the API key in your config file. To make the file private, run: chmod 600 %s\n",
			shellQuote(cfg.ExposedFile))
	}
	return cfg, nil
}

// shellQuote quotes s as one word for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// errMissingAPIKey has the code of a rejected key, so scripts handle both as
// an authentication error.
var errMissingAPIKey = api.NewAPIErrorWithDetails(
	api.ErrInvalidAPIKey.ErrorCode,
	"API key not configured",
	"Run 'hevycli config init' to set up, or set HEVYCLI_API_KEY",
)

// NewClient loads the config file that cmd uses (see ConfigPath) and returns
// a Hevy API client for its API key and base URL, together with the config.
// Every command that calls the API gets its client here.
func NewClient(cmd *cobra.Command) (*api.Client, *config.Config, error) {
	cfg, err := LoadConfig(cmd)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load config: %w", err)
	}

	apiKey := cfg.GetAPIKey()
	if apiKey == "" {
		return nil, nil, errMissingAPIKey
	}

	return api.NewClient(apiKey, api.WithBaseURL(cfg.API.BaseURL)), cfg, nil
}
