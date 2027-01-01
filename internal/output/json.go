package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// JSONFormatter formats output as JSON
type JSONFormatter struct {
	opts   Options
	indent bool
}

// NewJSONFormatter creates a new JSON formatter
func NewJSONFormatter(opts Options) *JSONFormatter {
	return &JSONFormatter{
		opts:   opts,
		indent: true,
	}
}

// Format converts data to JSON format
func (f *JSONFormatter) Format(data interface{}) (string, error) {
	b, err := marshal(data)
	if err != nil || !f.indent {
		return string(b), err
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, b, "", "  "); err != nil {
		return "", err
	}
	return indented.String(), nil
}

// FormatError formats an error as JSON
func (f *JSONFormatter) FormatError(err error, help ...string) string {
	text, _ := f.Format(WithHelp{newErrorResponse(err), help})
	return text
}

// newErrorResponse returns the fields of err that JSON and axi show.
func newErrorResponse(err error) ErrorResponse {
	errObj := ErrorResponse{
		Error: ErrorDetail{
			Code:      ErrorCode(err),
			Message:   err.Error(),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}

	// The text of such an error also holds its code and details. Keep only its
	// message, next to what the wrapping errors say.
	var detailed interface {
		error
		Message() string
		Details() string
	}
	if errors.As(err, &detailed) {
		errObj.Error.Message = strings.Replace(err.Error(), detailed.Error(), detailed.Message(), 1)
		errObj.Error.Details = detailed.Details()
	}
	var answered interface{ Status() int }
	if errors.As(err, &answered) {
		errObj.Error.Status = answered.Status()
	}

	return errObj
}

// ErrorCode returns the code of err. Commands wrap errors that have one with %w, so this
// searches the whole chain.
func ErrorCode(err error) string {
	var coder interface{ Code() string }
	if errors.As(err, &coder) {
		return coder.Code()
	}
	return "GENERAL_ERROR"
}

// ErrorResponse represents an error in JSON and axi
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error details
type ErrorDetail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Details   string `json:"details,omitempty"`
	Status    int    `json:"status,omitempty"`
	Timestamp string `json:"timestamp"`
}
