package config

import (
	"errors"
	"fmt"

	"github.com/obay/hevycli/internal/api"
)

// keyCheckError describes a failed ValidateAuth. Only a key that the API
// rejected is invalid; any other failure says nothing about the key.
func keyCheckError(err error) error {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) && apiErr.Code() == api.ErrInvalidAPIKey.Code() {
		return fmt.Errorf("invalid API key: %w", err)
	}
	return fmt.Errorf("the API key could not be checked, so it was not saved: %w", err)
}
