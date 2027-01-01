package cmdutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/toon"
)

// recordKinds are the records that hevycli writes with ParseRecord. Each is also the
// outer key of its file, which a routine or workout can leave out. withArticle is the
// kind in a sentence, and example shows the fields in the advice of an error. printed is
// what get prints of it, when a file can have those fields too.
var recordKinds = []struct {
	kind, withArticle, example string
	printed                    any
}{
	{"routine", "a routine", `"title": "...", "exercises": [...]`, api.Routine{}},
	{"workout", "a workout", `"title": "...", "exercises": [...]`, api.Workout{}},
	{"exercise", "an exercise", `"title": "...", "exercise_type": "...", "muscle_group": "...", "equipment_category": "..."`, nil},
}

// ParseRecord reads data, the content of a file, into req, a pointer to the request.
// record points to the struct in req that is behind the file's outer key, and kind, one
// of recordKinds, is that key. A routine or workout can also stand alone, without the
// outer key, as get prints it; see standsAlone.
//
// It refuses a file from which nothing was read into record. Flags such as --title could
// otherwise make the request complete, and the file's content would be lost.
//
// It also refuses a routine or workout that is not whole; see checkWhole.
//
// The file is JSON or, with toon.On, TOON. TOON is turned into JSON first, so that what
// is sent and refused does not depend on the format. Only a field that hevycli does not
// know is refused in TOON and dropped in JSON; see checkFields.
func ParseRecord(kind string, data []byte, req, record any) error {
	inTOON := toon.On && isTOON(data)
	if inTOON {
		var err error
		if data, err = recordFromTOON(kind, data); err != nil {
			return err
		}
	}

	if fields := standsAlone(kind, data); fields != nil {
		if err := json.Unmarshal(data, record); err != nil {
			return unreadable(data, inTOON, record, err)
		}
		if err := checkKind(kind, fields, record); err != nil {
			return err
		}
		if err := checkFields(kind, inTOON, data, record); err != nil {
			return err
		}
		return checkWhole(kind, inTOON, record)
	}

	err := json.Unmarshal(data, req)
	// Whether something was read decides, not which keys the file has: encoding/json
	// also accepts a key in other capitals, and such a file is fine.
	if err == nil && !reflect.ValueOf(record).Elem().IsZero() {
		if err := checkFields(kind, inTOON, data, record); err != nil {
			return err
		}
		if kind == "exercise" {
			return nil // its flags can fill the gaps, so exercise create checks it
		}
		return checkWhole(kind, inTOON, record)
	}
	if problem := noRecord(kind, withArticle(kind), data, err != nil); problem != "" {
		return InvalidInputf(`%s; nothing was sent. %s`, problem, recordAdvice(kind, inTOON))
	}
	return unreadable(data, inTOON, req, err)
}

// unreadable is the error for data that could not be read into target. data is JSON, also
// when it was made from a TOON file.
func unreadable(data []byte, inTOON bool, target any, err error) error {
	problem := toon.WrongType(data, target)
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax): // the character before Offset is the one that is wrong
		before := data[:max(0, min(int(syntax.Offset), len(data))-1)]
		problem = fmt.Sprintf("line %d: %v", 1+bytes.Count(before, []byte("\n")), err)
	case problem != "":
	case errors.As(err, &typ): // a number that does not fit; err has names from the Go code
		problem = fmt.Sprintf("%q cannot be %s", typ.Field, typ.Value)
	default:
		problem = err.Error()
	}
	if inTOON {
		return InvalidInputf("%s; nothing was sent", problem)
	}
	return InvalidInputf("failed to parse JSON: %s", problem)
}

// recordAdvice says how a file holds a record of kind, in the format that the file has.
func recordAdvice(kind string, inTOON bool) string {
	var example string
	for _, k := range recordKinds {
		if k.kind == kind {
			example = k.example
		}
	}
	switch {
	case kind == "exercise" && inTOON:
		return "The exercise needs its outer name, with the fields indented below exercise: on lines of their own: title, exercise_type, muscle_group and equipment_category"
	case kind == "exercise":
		return fmt.Sprintf(`The exercise must be inside the outer key "exercise": {"exercise": {%s}}`, example)
	case inTOON:
		return fmt.Sprintf(`The %s can be as "hevycli %s get" prints it with -o axi, or have its fields indented below %s: on a line of its own`, kind, kind, kind)
	}
	return fmt.Sprintf(`The %s can be as "hevycli %s get" prints it with -o json, or inside the outer key "%s": {"%s": {%s}}`,
		kind, kind, kind, kind, example)
}

// checkFields refuses a field that hevycli does not know in data, made from a TOON file.
// The second line of a text looks like one, such as Rest: 90 below notes: Slow, and would be
// lost. The fields that get prints and nothing sends, such as index, are known. record is
// what the file was read into.
func checkFields(kind string, inTOON bool, data []byte, record any) error {
	if !inTOON {
		return nil // a text cannot run over into a field there
	}
	var file map[string]any
	if err := json.Unmarshal(data, &file); err != nil {
		return err
	}
	delete(file, toon.EndMarkName)

	var value any = file
	place := ""
	for name, inside := range file {
		if strings.EqualFold(name, kind) {
			value, place = inside, strconv.Quote(name)
		}
	}
	if place != "" {
		for _, name := range slices.Sorted(maps.Keys(file)) {
			if !strings.EqualFold(name, kind) {
				return InvalidInputf(`%q beside %s would not be sent; nothing was sent. Move it into %s or remove it`, name, place, place)
			}
		}
	}

	targets := []any{record}
	for _, k := range recordKinds {
		if k.kind == kind && k.printed != nil {
			targets = append(targets, k.printed)
		}
	}
	if problem := toon.UnknownField(value, place, targets...); problem != "" {
		return InvalidInputf(`%s; nothing was sent. If it is the second line of a text, put the whole text on one line in double quotes, such as "First\nSecond". Otherwise correct its name or remove it`, problem)
	}
	return nil
}

// withArticle returns the kind of a record as it stands in a sentence.
func withArticle(kind string) string {
	for _, k := range recordKinds {
		if k.kind == kind {
			return k.withArticle
		}
	}
	return "a " + kind
}

// standsAlone returns the names of the fields in data, in lower case, when data is a
// routine or workout without its outer key: an object with a title or exercises. It
// returns nil when it is not, and always for an exercise: the fields that exercise create
// sends have other names than those that exercise get prints.
func standsAlone(kind string, data []byte) map[string]bool {
	var file map[string]json.RawMessage
	if kind == "exercise" || json.Unmarshal(data, &file) != nil {
		return nil
	}
	fields := map[string]bool{}
	for name, value := range file {
		name = strings.ToLower(name) // encoding/json accepts any capitals
		if name == kind {
			return nil
		}
		for _, k := range recordKinds {
			if name == k.kind && value[0] == '{' {
				return nil // the outer key of another record
			}
		}
		fields[name] = true
	}
	if !fields["title"] && !fields["exercises"] {
		return nil
	}
	return fields
}

// checkKind refuses a record that stands alone and is of the other kind. A routine and a
// workout both have a title and exercises, and no outer key says which one it is. fields
// are the names in the file, and record is what was read from it.
func checkKind(kind string, fields map[string]bool, record any) error {
	other, foreign := "a workout", []string{"start_time", "end_time", "routine_id", "description", "is_private"}
	if kind == "workout" {
		other, foreign = "a routine", []string{"folder_id"}
	}
	for _, field := range foreign {
		if fields[field] {
			return InvalidInputf(`the file seems to hold %s, not a %s: it has "%s"; nothing was sent. If it is a %s, remove "%s" from the file`,
				other, kind, field, kind, field)
		}
	}
	if kind != "workout" {
		return nil
	}

	sent, err := json.Marshal(record) // read back for the reason in checkWhole
	if err != nil {
		return err
	}
	var times struct {
		Start string `json:"start_time"`
		End   string `json:"end_time"`
	}
	if err := json.Unmarshal(sent, &times); err != nil {
		return err
	}
	for _, field := range []struct{ name, value string }{{"start_time", times.Start}, {"end_time", times.End}} {
		if strings.TrimSpace(field.value) == "" {
			return InvalidInputf(`the workout has no "%s"; nothing was sent. Without the outer key "workout", the file needs "start_time" and "end_time", because it could be a routine otherwise`,
				field.name)
		}
	}
	return nil
}

// checkWhole refuses a routine or workout without its exercises, an exercise without its
// template ID or sets, and a set without its type. A create or update sends the whole
// record, so what is missing or misspelled could be removed in Hevy. A list that is
// empty but written out is whole.
func checkWhole(kind string, inTOON bool, record any) error {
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
	empty := func(field string) string {
		if inTOON {
			return field + ": []"
		}
		return `"` + field + `": []`
	}
	if whole.Exercises == nil {
		return missing("the "+kind, "exercises", "A "+kind+" without exercises needs "+empty("exercises"))
	}
	for i, exercise := range whole.Exercises {
		where := fmt.Sprintf("exercise %d", i+1)
		if strings.TrimSpace(exercise.TemplateID) == "" {
			return missing(where, "exercise_template_id", `"hevycli exercise search" finds the ID`)
		}
		if exercise.Sets == nil {
			return missing(where, "sets", "An exercise without sets needs "+empty("sets"))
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
