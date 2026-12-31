package output

import (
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
	var b []byte
	var err error

	if f.indent {
		b, err = json.MarshalIndent(data, "", "  ")
	} else {
		b, err = json.Marshal(data)
	}

	if err != nil {
		return "", err
	}
	return string(b), nil
}

// FormatError formats an error as JSON
func (f *JSONFormatter) FormatError(err error) string {
	b, _ := json.MarshalIndent(newErrorResponse(err), "", "  ")
	return string(b)
}

// newErrorResponse returns the fields of err that JSON and axi show.
func newErrorResponse(err error) ErrorResponse {
	errObj := ErrorResponse{
		Error: ErrorDetail{
			Code:      "GENERAL_ERROR", // unless err has its own
			Message:   err.Error(),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}

	// Commands wrap errors that have a code with %w, so search the whole chain for a code.
	var coder interface{ Code() string }
	if errors.As(err, &coder) {
		errObj.Error.Code = coder.Code()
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

	return errObj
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
	Timestamp string `json:"timestamp"`
}
