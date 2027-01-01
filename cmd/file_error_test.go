package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The error for a broken file names the line, as the one for TOON does.
func TestBrokenJSONFileNamesTheLine(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"missing comma", "{\n  \"title\": \"Old\"\n  \"exercises\": []\n}", "line 3: invalid character"},
		{"comma at the end", "{\n  \"title\": \"Old\",\n}", "line 3: invalid character"},
		{"cut off", "{\n  \"title\": \"Old\",\n  \"exercises\": [\n", "line 3: unexpected end of JSON input"},
		{"text on two lines", "{\n  \"notes\": \"First\n  Second\"\n}", "line 2: invalid character '\\n' in string"},
		{"Windows line breaks", "{\r\n  \"title\": Old\r\n}", "line 2: invalid character"},
		{"one line", `{title: Old}`, "line 1: invalid character"},
	}
	for _, write := range fileWrites {
		for _, tt := range tests {
			t.Run(strings.Join(write.args, " ")+"/"+tt.name, func(t *testing.T) {
				res, sent := runWithStdin(t, tt.content, append(write.args, "--title", "New", "--file", "-", "-o", "json")...)

				assert.Contains(t, refusedMessage(t, res, sent), "failed to parse JSON: "+tt.want)
			})
		}
	}
}

// The error for a value of the wrong type names the field and where it is, without names
// from the Go code.
func TestWrongTypeInJSONFileNamesTheField(t *testing.T) {
	const sets = `"exercises":[{"exercise_template_id":"D04AC939","sets":[{"type":"normal"},{"type":"normal",%}]}]`
	tests := []struct{ name, kind, record, want string }{
		{"title", "routine", `{"title":100,"exercises":[]}`, `"title"@ is a number, but has to be text: put it in double quotes, such as "100"`},
		{"weight in quotes", "routine", `{"title":"Old",` + strings.Replace(sets, "%", `"weight_kg":"60"`, 1) + `}`,
			`"weight_kg" in item 2 of "sets" in item 1 of "exercises"@ is text, but has to be a number: write it without quotes`},
		{"decimal distance", "workout", `{"title":"Old","start_time":"a","end_time":"b",` + strings.Replace(sets, "%", `"distance_meters":100.5`, 1) + `}`,
			`"distance_meters" in item 2 of "sets" in item 1 of "exercises"@ is a decimal, but has to be a whole number`},
		{"too large", "routine", `{"title":"Old",` + strings.Replace(sets, "%", `"reps":1e30`, 1) + `}`, `reps" cannot be number 1e30`},
		{"is_private", "workout", `{"title":"Old","start_time":"a","end_time":"b","is_private":"yes","exercises":[]}`,
			`"is_private"@ is text, but has to be true or false`},
	}
	for _, tt := range tests {
		for _, write := range writes {
			for _, wrapped := range []bool{false, true} {
				content, want := tt.record, strings.Replace(tt.want, "@", "", 1)
				if wrapped {
					content, want = `{"`+tt.kind+`":`+content+`}`, strings.Replace(tt.want, "@", ` in "`+tt.kind+`"`, 1)
				}
				t.Run(tt.name+"/"+write.args[0]+"/"+map[bool]string{false: "alone", true: "wrapped"}[wrapped], func(t *testing.T) {
					res, sent := runWithStdin(t, content, append(append([]string{tt.kind}, write.args...), "--file", "-", "-o", "json")...)

					message := refusedMessage(t, res, sent)
					assert.Contains(t, message, want)
					assert.NotRegexp(t, `Go (value|struct)|api\.`, message)
				})
			}
		}
	}
}

// Whoever wrote TOON gets advice in TOON.
func TestAdviceIsInTheFormatOfTheFile(t *testing.T) {
	const times = "title: Old\nstart_time: 2026-12-01T09:00:00Z\nend_time: 2026-12-01T10:00:00Z\nis_private: true\n"
	tests := []struct {
		kind, content string
		want          []string
	}{
		{"routine", "", []string{`"hevycli routine get" prints it with -o axi`, "indented below routine:"}},
		{"workout", "routine:\n  title: Old\n", []string{`"hevycli workout get" prints it with -o axi`, "indented below workout:"}},
		{"exercise", "title: Old\n", []string{"indented below exercise:", "title, exercise_type, muscle_group and equipment_category"}},
		{"routine", "title: Old\n", []string{"needs exercises: []"}},
		{"workout", times, []string{"needs exercises: []"}},
		{"routine", "title: Old\nexercises[1]:\n  - exercise_template_id: D04AC939\n", []string{"needs sets: []"}},
	}
	for _, tt := range tests {
		t.Run(tt.kind+"/"+tt.content, func(t *testing.T) {
			res, sent := runTOON(t, tt.content+"end_of: "+tt.kind, false, tt.kind, "create", "--title", "New")

			message := refusedMessage(t, res, sent)
			for _, want := range tt.want {
				assert.Contains(t, message, want)
			}
			assert.NotContains(t, message, "-o json")
			assert.NotRegexp(t, `": [\[{]`, message, "JSON in the advice")
		})
	}
}
