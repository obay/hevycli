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
		// When the file loads without the environment, a HEVYCLI_* variable
		// is at fault, not the file.
		if _, fileErr := LoadConfigFile(cmd); fileErr != nil {
			return nil, fileErr
		}
		return nil, err
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); cfg.ExposedFile != "" && !quiet {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(),
			"Warning: other users on this computer may be able to read the API key in your config file. To make the file private, run: chmod 600 %s\n",
			shellQuote(cfg.ExposedFile))
	}
	return cfg, nil
}

// LoadConfigFile loads the config file that cmd uses (see ConfigPath) without
// the environment, for commands that save it. A file that --config names and
// that does not load is a mistake in what the user passed; the default file,
// which the user did not pass, is not.
func LoadConfigFile(cmd *cobra.Command) (*config.Config, error) {
	path := ConfigPath(cmd)
	cfg, err := config.LoadFile(path)
	if err != nil && path != "" {
		return nil, InvalidInput(err)
	}
	return cfg, err
}

// CheckBaseURL returns an error when no request can be sent to the API address
// that cfg gives cmd. Like a file that does not load, a bad address is a
// mistake in what the user passed only when it is in the --config file.
func CheckBaseURL(cmd *cobra.Command, cfg *config.Config) error {
	err := cfg.ValidateBaseURL()
	if err != nil && ConfigPath(cmd) != "" && !config.BaseURLFromEnv() {
		return InvalidInput(err)
	}
	return err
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
	"Run 'hevycli config set api-key <key>', or set HEVYCLI_API_KEY",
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
	if err := CheckBaseURL(cmd, cfg); err != nil {
		return nil, nil, err
	}

	return api.NewClient(apiKey, api.WithBaseURL(cfg.API.BaseURL)), cfg, nil
}
