package cmdutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/obay/hevycli/internal/toon"
)

// ReadTOON lets ParseRecord read TOON as well as JSON. It is off in every build, and no
// flag, setting or variable of the environment turns it on: only tests do, until axi, the
// output in TOON, is complete. See "Switched off means refused" in docs/plan.md.
var ReadTOON bool

// isTOON reports whether data, the content of a file, is read as TOON: when it does not
// start like a JSON object. A file that is empty or holds another JSON value, such as a
// list, holds no record in either format, and the errors for JSON say so.
func isTOON(data []byte) bool {
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\ufeff")))
	return len(data) > 0 && data[0] != '{' && !json.Valid(data)
}

// recordFromTOON returns the TOON file data as JSON.
//
// The file has to end with an end mark such as end_of: routine. TOON does not show that
// its end is missing, and a record that was cut off would replace the whole one in Hevy.
// The mark stays in the JSON, where nothing reads it: taking it off before would hide that
// it is there twice, as in two files after each other.
func recordFromTOON(kind string, data []byte) ([]byte, error) {
	converted, err := toon.ToJSON(data)

	lines := strings.Split(strings.TrimRight(string(data), " \r\n"), "\n")
	name, marked := strings.CutPrefix(lines[len(lines)-1], "end_of:")
	name = strings.Trim(name, ` "`)
	if !marked || name != kind {
		for _, other := range recordKinds {
			if marked && name == other.kind {
				return nil, InvalidInputf(`the file holds %s, not %s: its last line is "end_of: %s"; nothing was sent`,
					other.withArticle, withArticle(kind), name)
			}
		}
		// Whoever only adds the line to a file that was cut sends it without its end. So
		// the line comes last, after what has to be checked first.
		mistake := ""
		if err != nil {
			mistake = fmt.Sprintf(" It also has a mistake, which a cut can cause: %v.", err)
		}
		return nil, InvalidInputf(`the file may be cut off: it does not start with "{", so it is read as TOON, and its last line is not the end mark; nothing was sent.%s `+
			`Check that the file holds the %s to its end, down to the last field of the last set. Only then add this as its last line, not indented: end_of: %s`,
			mistake, kind, kind)
	}
	if err != nil {
		return nil, InvalidInputf("failed to read the file as TOON: %w; nothing was sent", err)
	}
	return converted, nil
}
