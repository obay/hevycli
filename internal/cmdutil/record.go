package cmdutil

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
)

// recordKinds are the records that hevycli writes with ParseRecord. Each is also the
// outer key of its file.
var recordKinds = []string{"routine", "workout"}

// ParseRecord reads data, the content of a file, into req, a pointer to the request.
// record points to the struct in req that is behind the file's outer key, and kind, one
// of recordKinds, is that key.
//
// It refuses a file from which nothing was read into record. Flags such as --title could
// otherwise make the request complete, and the file's content would be lost.
func ParseRecord(kind string, data []byte, req, record any) error {
	err := json.Unmarshal(data, req)
	// Whether something was read decides, not which keys the file has: encoding/json
	// also accepts a key in other capitals, and such a file is fine.
	if err == nil && !reflect.ValueOf(record).Elem().IsZero() {
		return nil
	}
	if problem := noRecord(kind, data, err != nil); problem != "" {
		return InvalidInputf(`%s; nothing was sent. The %s must be inside the outer key "%s": {"%s": {"title": "...", "exercises": [...]}}`,
			problem, kind, kind, kind)
	}
	return InvalidInputf("failed to parse JSON: %w", err)
}

// noRecord says why data holds no record of this kind. It returns "" when the file did
// not parse for another reason, such as broken JSON or a wrong type further inside.
func noRecord(kind string, data []byte, failed bool) string {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return "the file is empty"
	}
	if !json.Valid(data) {
		return ""
	}
	if typ := notObject(data); typ != "" {
		return "the file holds " + typ + ", not a " + kind
	}

	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		return ""
	}
	keys := map[string]bool{}
	for name, value := range file {
		name = strings.ToLower(name)
		keys[name] = true
		if typ := notObject(value); name == kind && typ != "" {
			return `"` + kind + `" in the file holds ` + typ + ", not a " + kind
		}
	}
	if failed {
		return ""
	}
	if keys[kind] {
		return `"` + kind + `" in the file holds no ` + kind + " data"
	}
	for _, other := range recordKinds {
		if keys[other] {
			return "the file holds a " + other + ", not a " + kind
		}
	}
	return `the file has no "` + kind + `" key`
}

// notObject names the type of value, which is valid JSON without white space around it.
// It returns "" for an object and for null, which hold no value of another type.
func notObject(value []byte) string {
	switch value[0] {
	case '{', 'n':
		return ""
	case '[':
		return "a list"
	case '"':
		return "a string"
	case 't', 'f':
		return "true or false"
	default:
		return "a number"
	}
}
