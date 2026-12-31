package cmdutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// recordKinds are the records that hevycli writes with ParseRecord. Each is also the
// outer key of its file. withArticle is the kind in a sentence, and example shows the
// fields in the advice of an error.
var recordKinds = []struct{ kind, withArticle, example string }{
	{"routine", "a routine", `"title": "...", "exercises": [...]`},
	{"workout", "a workout", `"title": "...", "exercises": [...]`},
	{"exercise", "an exercise", `"title": "...", "exercise_type": "...", "muscle_group": "...", "equipment_category": "..."`},
}

// ParseRecord reads data, the content of a file, into req, a pointer to the request.
// record points to the struct in req that is behind the file's outer key, and kind, one
// of recordKinds, is that key.
//
// It refuses a file from which nothing was read into record. Flags such as --title could
// otherwise make the request complete, and the file's content would be lost.
//
// It also refuses a routine or workout that is not whole; see checkWhole.
func ParseRecord(kind string, data []byte, req, record any) error {
	err := json.Unmarshal(data, req)
	// Whether something was read decides, not which keys the file has: encoding/json
	// also accepts a key in other capitals, and such a file is fine.
	if err == nil && !reflect.ValueOf(record).Elem().IsZero() {
		if kind == "exercise" {
			return nil // its flags can fill the gaps, so exercise create checks it
		}
		return checkWhole(kind, record)
	}
	var withArticle, example string
	for _, k := range recordKinds {
		if k.kind == kind {
			withArticle, example = k.withArticle, k.example
		}
	}
	if problem := noRecord(kind, withArticle, data, err != nil); problem != "" {
		return InvalidInputf(`%s; nothing was sent. The %s must be inside the outer key "%s": {"%s": {%s}}`,
			problem, kind, kind, kind, example)
	}
	return InvalidInputf("failed to parse JSON: %w", err)
}

// checkWhole refuses a routine or workout without its exercises, an exercise without its
// template ID or sets, and a set without its type. A create or update sends the whole
// record, so what is missing or misspelled could be removed in Hevy. A list that is
// empty but written out is whole.
func checkWhole(kind string, record any) error {
	// Read back from what would be sent, where the fields have one name in every request
	// and a missing list is null.
	sent, err := json.Marshal(record)
	if err != nil {
		return err
	}
	var whole struct {
		Exercises []struct {
			TemplateID string `json:"exercise_template_id"`
			Sets       []struct {
				Type string `json:"type"`
			} `json:"sets"`
		} `json:"exercises"`
	}
	if err := json.Unmarshal(sent, &whole); err != nil {
		return err
	}

	missing := func(where, field, advice string) error {
		return InvalidInputf(`%s has no "%s"; nothing was sent. Add it to the file, or correct its name there. %s`, where, field, advice)
	}
	if whole.Exercises == nil {
		return missing("the "+kind, "exercises", `A `+kind+` without exercises needs "exercises": []`)
	}
	for i, exercise := range whole.Exercises {
		where := fmt.Sprintf("exercise %d", i+1)
		if strings.TrimSpace(exercise.TemplateID) == "" {
			return missing(where, "exercise_template_id", `"hevycli exercise search" finds the ID`)
		}
		if exercise.Sets == nil {
			return missing(where, "sets", `An exercise without sets needs "sets": []`)
		}
		for j, set := range exercise.Sets {
			if strings.TrimSpace(set.Type) == "" {
				return missing(fmt.Sprintf("set %d of %s", j+1, where), "type",
					`It is "normal", "warmup", "failure" or "dropset"`)
			}
		}
	}
	return nil
}

// noRecord says why data holds no record of this kind. It returns "" when the file did
// not parse for another reason, such as broken JSON or a wrong type further inside.
func noRecord(kind, withArticle string, data []byte, failed bool) string {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return "the file is empty"
	}
	if !json.Valid(data) {
		return ""
	}
	if typ := notObject(data); typ != "" {
		return "the file holds " + typ + ", not " + withArticle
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
			return `"` + kind + `" in the file holds ` + typ + ", not " + withArticle
		}
	}
	if failed {
		return ""
	}
	if keys[kind] {
		return `"` + kind + `" in the file holds no ` + kind + " data"
	}
	for _, other := range recordKinds {
		if keys[other.kind] {
			return "the file holds " + other.withArticle + ", not " + withArticle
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
