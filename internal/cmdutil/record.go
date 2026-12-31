package cmdutil

import (
	"encoding/json"
	"reflect"
	"strings"
)

// CheckRecord refuses a file from which nothing was read into record, the struct behind
// the file's outer key. Flags such as --title could otherwise make the request complete,
// and the file's content would be lost. kind is "routine" or "workout", which is also
// the outer key. data is the file, already parsed once without an error.
//
// Whether something was read decides, not which keys the file has: encoding/json also
// accepts a key in other capitals, and such a file is fine.
func CheckRecord(kind string, data []byte, record any) error {
	if !reflect.ValueOf(record).IsZero() {
		return nil
	}

	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		return InvalidInputf("failed to parse JSON: %w", err)
	}
	has := func(key string) bool {
		for name := range file {
			if strings.EqualFold(name, key) {
				return true
			}
		}
		return false
	}
	other := "workout"
	if kind == "workout" {
		other = "routine"
	}

	problem := `the file has no "` + kind + `" key`
	switch {
	case has(kind):
		problem = `"` + kind + `" in the file holds no ` + kind + ` data`
	case has(other):
		problem = `the file holds a ` + other + `, not a ` + kind
	}
	return InvalidInputf(`%s; nothing was sent. The %s must be inside the outer key "%s": {"%s": {"title": "...", "exercises": [...]}}`,
		problem, kind, kind, kind)
}
