// Package toon turns JSON into TOON, a text format with less punctuation, and back. It is
// the only package that uses the TOON library; docs/adr/0004-read-and-write-toon-with-toon-go.md
// has the reasons and the rules.
package toon

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"

	lib "github.com/toon-format/toon-go"
)

// maxWhole is 2^53 - 1. The library holds every number as a float64, which changes some
// of the whole numbers beyond it.
const maxWhole int64 = 1<<53 - 1 // an int has 32 bits on some machines

// FromJSON returns the JSON document data as TOON, with its fields in the same order and
// without a final line break. A number that the library would change is an error.
func FromJSON(data []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := ordered(decoder, "")
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("more than one JSON value")
	}
	return lib.Marshal(value)
}

// ordered reads the next value of decoder. It returns an object as the library's own
// type, because the library sorts the fields of a Go map. place says where the value is.
func ordered(decoder *json.Decoder, place string) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token := token.(type) {
	case json.Number:
		// A number that does not fit a float64 is an error here too; the library would
		// write it as text.
		if f, err := token.Float64(); err != nil || math.Abs(f) > float64(maxWhole) {
			return nil, fmt.Errorf("%s is a number beyond %d, which TOON would change", place, maxWhole)
		}
		return token, nil
	case json.Delim:
		if token == '[' {
			list := []any{}
			for decoder.More() {
				item, err := ordered(decoder, inList(len(list), place))
				if err != nil {
					return nil, err
				}
				list = append(list, item)
			}
			_, err := decoder.Token() // the closing bracket
			return list, err
		}
		object := lib.Object{}
		for decoder.More() {
			name, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, _ := name.(string) // the decoder accepts nothing else here
			value, err := ordered(decoder, inObject(key, place))
			if err != nil {
				return nil, err
			}
			object.Fields = append(object.Fields, lib.Field{Key: key, Value: value})
		}
		_, err := decoder.Token() // the closing brace
		return object, err
	}
	return token, nil
}

// ToJSON returns the TOON document data as JSON. The order of the fields is lost.
//
// It is stricter than TOON where a mistake would change a record without a word: a number
// that the library would change, a field given twice in other capitals, which JSON takes
// for the same, and the signs of a text with several lines that is not in quotes.
func ToJSON(data []byte) ([]byte, error) {
	value, err := lib.Decode(data) // strict: a wrong number of rows and a field given twice are errors
	if err != nil {
		return nil, err
	}
	if line := unquotedBackslash(data); line > 0 {
		return nil, fmt.Errorf(`line %d: a \ outside quotes is not read as a line break or another character; put the whole text in quotes, and write a \ that belongs to it as \\`, line)
	}
	if err := check(value, ""); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

// fieldName matches every name that Hevy and hevycli use.
var fieldName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// check refuses the numbers and names in value that ToJSON does not accept.
func check(value any, place string) error {
	switch value := value.(type) {
	case float64:
		if math.Abs(value) > float64(maxWhole) {
			return fmt.Errorf("%s is a number beyond %d, which TOON would change; if it is text, put it in quotes, otherwise use JSON",
				place, maxWhole)
		}
	case []any:
		for i, item := range value {
			if err := check(item, inList(i, place)); err != nil {
				return err
			}
		}
	case map[string]any:
		seen := map[string]string{}
		for _, name := range slices.Sorted(maps.Keys(value)) {
			if !fieldName.MatchString(name) {
				return fmt.Errorf(`%q is not the name of a field; a text with several lines goes on one line, in quotes, with \n for each line break`, name)
			}
			if first, ok := seen[strings.ToLower(name)]; ok {
				return fmt.Errorf("%q and %q are the same field, given twice", first, name)
			}
			seen[strings.ToLower(name)] = name
			if err := check(value[name], inObject(name, place)); err != nil {
				return err
			}
		}
	}
	return nil
}

// unquotedBackslash returns the number of the first line of data with a backslash outside
// quotes, or 0. TOON takes it as it is, so notes: First\nSecond would be saved with a
// backslash and an n in it. The library writes every text with a backslash in quotes.
func unquotedBackslash(data []byte) int {
	for i, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " "), "#") {
			continue // a comment
		}
		value := false // whether the line's first colon, which ends the name, was seen
		start := true  // whether a quote here opens a quoted text; elsewhere it is part of a text
		for j := 0; j < len(line); j++ {
			switch c := line[j]; {
			case c == '"' && start:
				for j++; j < len(line) && line[j] != '"'; j++ {
					if line[j] == '\\' {
						j++
					}
				}
				start = false
			case c == '\\':
				return i + 1
			case c == ' ':
			case c == ':':
				start, value = !value, true
			case c == '-':
				start = strings.TrimSpace(line[:j]) == ""
			default:
				start = strings.IndexByte(",|\t{[", c) >= 0
			}
		}
	}
	return 0
}

// inObject and inList say where a value is, such as "reps" in item 2 of "sets".
func inObject(name, place string) string {
	if place == "" {
		return fmt.Sprintf("%q", name)
	}
	return fmt.Sprintf("%q in %s", name, place)
}

func inList(index int, place string) string {
	if place == "" {
		place = "the list"
	}
	return fmt.Sprintf("item %d of %s", index+1, place)
}
