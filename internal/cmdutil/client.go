package cmdutil

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/config"
)

// NewClient loads the config file that cmd uses (see ConfigPath) and returns
// a Hevy API client for its API key and base URL, together with the config.
// Every command that calls the API gets its client here.
func NewClient(cmd *cobra.Command) (*api.Client, *config.Config, error) {
	cfg, err := config.Load(ConfigPath(cmd))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load config: %w", err)
	}

	apiKey := cfg.GetAPIKey()
	if apiKey == "" {
		return nil, nil, fmt.Errorf("API key not configured. Run 'hevycli config init' to set up")
	}

	return api.NewClient(apiKey, api.WithBaseURL(cfg.API.BaseURL)), cfg, nil
}
