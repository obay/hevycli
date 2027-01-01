package output

import (
	"bytes"
	"encoding/json"
)

// WithHelp is a result followed by the next commands to run. As JSON and axi it is the
// result, an object, with one more field at its end: help.
type WithHelp struct {
	Result any
	Help   []string
}

// MarshalJSON returns the result with its help. Commands have placeholders such as
// <workout-id>, which json.Marshal would write with the codes of < and >: see marshal.
func (w WithHelp) MarshalJSON() ([]byte, error) {
	result, err := json.Marshal(w.Result)
	if err != nil || len(w.Help) == 0 {
		return result, err
	}
	var help bytes.Buffer
	encoder := json.NewEncoder(&help)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(w.Help); err != nil {
		return nil, err
	}
	return append(append(bytes.TrimSuffix(result, []byte("}")), `,"help":`...), append(bytes.TrimSpace(help.Bytes()), '}')...), nil
}

// marshal is json.Marshal, but it leaves < and > in the help of a WithHelp as they are. A
// result itself is written as before.
func marshal(data any) ([]byte, error) {
	if w, ok := data.(WithHelp); ok {
		return w.MarshalJSON()
	}
	return json.Marshal(data)
}

// NextSteps returns the lines that show help to a person, after an empty line, or "" when
// there is none.
func NextSteps(help []string) string {
	if len(help) == 0 {
		return ""
	}
	lines := "\nNext:\n"
	for _, step := range help {
		lines += "  " + Sanitize(step) + "\n"
	}
	return lines
}
