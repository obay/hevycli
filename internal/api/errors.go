package api

import (
	"fmt"
	"net/http"
)

// Exit codes for different error types
const (
	ExitSuccess      = 0
	ExitGeneralError = 1
	ExitAuthError    = 3
	ExitRateLimited  = 4
	ExitNetworkError = 5
	ExitNotFound     = 6
)

// APIError represents an error from the Hevy API
type APIError struct {
	ErrorCode    string `json:"code"`
	ErrorMessage string `json:"message"`
	ErrorDetails string `json:"details,omitempty"`
	// HTTPStatus is the status that Hevy answered with, or 0 when that is not why the
	// request failed.
	HTTPStatus int `json:"status,omitempty"`

	// MayBeSaved says that Hevy may have saved the change all the same.
	MayBeSaved bool `json:"-"`
	// Refused says that Hevy answered with a 4xx that has no code of its own.
	Refused bool `json:"-"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	if e.ErrorDetails != "" {
		return fmt.Sprintf("%s: %s (%s)", e.ErrorCode, e.ErrorMessage, e.ErrorDetails)
	}
	return fmt.Sprintf("%s: %s", e.ErrorCode, e.ErrorMessage)
}

// Code returns the error code
func (e *APIError) Code() string {
	return e.ErrorCode
}

// Message returns what went wrong, without the code and the details
func (e *APIError) Message() string {
	return e.ErrorMessage
}

// Details returns more about the error, or "" when there is nothing to add
func (e *APIError) Details() string {
	return e.ErrorDetails
}

// Status returns the HTTP status of the error, or 0 when it has none
func (e *APIError) Status() int {
	return e.HTTPStatus
}

// WithStatus returns a copy of e with its HTTP status
func (e *APIError) WithStatus(status int) *APIError {
	withStatus := *e
	withStatus.HTTPStatus = status
	return &withStatus
}

// ExitCode returns the appropriate exit code for this error
func (e *APIError) ExitCode() int {
	switch e.ErrorCode {
	case "INVALID_API_KEY", "UNAUTHORIZED":
		return ExitAuthError
	case "RATE_LIMITED":
		return ExitRateLimited
	case "NETWORK_ERROR":
		return ExitNetworkError
	case "NOT_FOUND":
		return ExitNotFound
	default:
		return ExitGeneralError
	}
}

// NewAPIError creates a new API error
func NewAPIError(code, message string) *APIError {
	return &APIError{
		ErrorCode:    code,
		ErrorMessage: message,
	}
}

// NewAPIErrorWithDetails creates a new API error with additional details
func NewAPIErrorWithDetails(code, message, details string) *APIError {
	return &APIError{
		ErrorCode:    code,
		ErrorMessage: message,
		ErrorDetails: details,
	}
}

// Common API errors
var (
	ErrInvalidAPIKey = NewAPIErrorWithDetails(
		"INVALID_API_KEY",
		"The provided API key is invalid or expired",
		"Please verify your API key at https://hevy.com/settings?developer",
	).WithStatus(http.StatusUnauthorized)

	ErrForbidden = NewAPIErrorWithDetails(
		"FORBIDDEN",
		"Access forbidden",
		"Hevy Pro subscription required for API access",
	).WithStatus(http.StatusForbidden)

	ErrNotFound = NewAPIError(
		"NOT_FOUND",
		"Resource not found",
	).WithStatus(http.StatusNotFound)

	ErrRateLimited = NewAPIErrorWithDetails(
		"RATE_LIMITED",
		"Rate limit exceeded",
		"Wait up to 5 minutes, or up to 24 hours for new workouts and images. Hevy does not say how long exactly",
	).WithStatus(http.StatusTooManyRequests)

	ErrNetworkError = NewAPIError(
		"NETWORK_ERROR",
		"Failed to connect to Hevy API",
	)
)
