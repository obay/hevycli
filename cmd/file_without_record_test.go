package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fileRecords are a routine and a workout as the fields of a file, without the outer
// key, and the other kind of record.
var fileRecords = []struct{ kind, other, fields string }{
	{"routine", "workout", `{"title":"Old","exercises":[{"exercise_template_id":"D04AC939","sets":[]}]}`},
	{"workout", "routine", `{"title":"Old","start_time":"2026-12-01T09:00:00Z","end_time":"2026-12-01T10:00:00Z",` +
		`"is_private":true,"exercises":[{"exercise_template_id":"D04AC939","sets":[]}]}`},
}

// overrides returns the flags to try with a write: none, and those that override the
// file, which can make a request complete although nothing was read from the file.
func overrides(kind, command string) [][]string {
	flags := [][]string{nil, {"--title", "New"}}
	switch kind + " " + command {
	case "routine create":
		flags = append(flags, []string{"--title", "New", "--folder", "42"})
	case "workout create":
		flags = append(flags, []string{"--title", "New", "--private"})
	}
	return flags
}

// A file from which no routine or workout is read must stop the command. With --title
// it was sent as a record without exercises, and the command reported success.
func TestWriteStopsWhenFileHasNoRecord(t *testing.T) {
	for _, rec := range fileRecords {
		key := `"` + rec.kind + `"`
		files := []struct {
			name, content string
			want          string // what the error says is wrong
		}{
			{"misspelled key", `{"` + rec.kind + `s":` + rec.fields + `}`, `has no ` + key + ` key`},
			{"empty object", `{}`, `has no ` + key + ` key`},
			{"null", `null`, `has no ` + key + ` key`},
			{"key is null", `{` + key + `:null}`, key + ` in the file holds no ` + rec.kind},
			{"key is empty", `{` + key + `:{}}`, key + ` in the file holds no ` + rec.kind},
			{"key of the other record", `{"` + rec.other + `":` + rec.fields + `}`,
				`holds a ` + rec.other + `, not a ` + rec.kind},
			{"key of an exercise", `{"exercise":{"title":"Old"}}`, `the file holds an exercise, not a ` + rec.kind},
			{"empty file", ``, `the file is empty`},
			{"only white space", " \n\t\r\n", `the file is empty`},
			{"list with the record", `[` + rec.fields + `]`, `the file holds a list, not a ` + rec.kind},
			{"empty list", `[]`, `the file holds a list, not a ` + rec.kind},
			{"string", `"x"`, `the file holds a string, not a ` + rec.kind},
			{"number", `-1`, `the file holds a number, not a ` + rec.kind},
			{"true", `true`, `the file holds true or false, not a ` + rec.kind},
			{"key with a list", `{` + key + `:[` + rec.fields + `]}`, key + ` in the file holds a list, not a ` + rec.kind},
			{"key with an empty list", `{` + key + `:[]}`, key + ` in the file holds a list, not a ` + rec.kind},
			{"key with a string", `{` + key + `:"x"}`, key + ` in the file holds a string, not a ` + rec.kind},
			{"key in capitals with a list", `{` + strings.ToUpper(key) + `:[]}`, key + ` in the file holds a list, not a ` + rec.kind},
		}
		for _, write := range writes {
			for _, flags := range overrides(rec.kind, write.args[0]) {
				for _, file := range files {
					name := strings.Join(append([]string{rec.kind, write.args[0]}, flags...), " ")
					t.Run(name+"/"+file.name, func(t *testing.T) {
						server := newFakeAPI(t, respond(http.StatusOK, `{"`+rec.kind+`":{"id":"x1","title":"New"}}`))
						args := append([]string{rec.kind}, write.args...)
						args = append(args, "--file", inputFile(t, file.content), "-o", "json")

						res := newCLI(t, server.URL).run(append(args, flags...)...)

						assert.Empty(t, server.requestKeys(), "nothing may be sent")
						assert.Equal(t, 1, res.exitCode)
						assert.Empty(t, res.stdout)
						var body struct {
							Error struct{ Code, Message string }
						}
						require.NoError(t, json.Unmarshal([]byte(res.stderr), &body), "stderr: %s", res.stderr)
						assert.Equal(t, "INVALID_INPUT", body.Error.Code)
						assert.Contains(t, body.Error.Message, file.want)
						assert.Contains(t, body.Error.Message, "nothing was sent")
						assert.Contains(t, body.Error.Message, `{`+key+`: {`, "how to correct it")
						assert.Contains(t, body.Error.Message, rec.kind+" get", "the other way to write it")
						assert.NotContains(t, body.Error.Message, "Go value", "no Go types")
					})
				}
			}
		}
	}
}

// A mistake elsewhere in the file keeps the parser's message, which says what it is: the
// outer key would be the wrong advice.
func TestWriteKeepsParserMessage(t *testing.T) {
	for _, rec := range fileRecords {
		key := `"` + rec.kind + `"`
		files := []struct{ name, content, want string }{
			{"truncated", `{` + key + `:{"title":"Old"`, "unexpected end of JSON input"},
			{"truncated list", `[`, "unexpected end of JSON input"},
			{"not JSON", `title: Old`, "invalid character"},
			{"wrong type of a field", `{` + key + `:{"title":5}}`, "title"},
		}
		for _, write := range writes {
			for _, file := range files {
				t.Run(rec.kind+" "+write.args[0]+"/"+file.name, func(t *testing.T) {
					server := newFakeAPI(t, respond(http.StatusOK, `{}`))
					args := append([]string{rec.kind}, write.args...)

					res := newCLI(t, server.URL).run(append(args, "--file", inputFile(t, file.content), "--title", "New")...)

					assert.Empty(t, server.requestKeys(), "nothing may be sent")
					assert.Equal(t, 1, res.exitCode)
					assert.Contains(t, res.stderr, "failed to parse JSON: ")
					assert.Contains(t, res.stderr, file.want)
					assert.NotContains(t, res.stderr, "outer key")
				})
			}
		}
	}
}

// Files that were read before are still read, however unusual.
func TestWriteSendsRecordFromFile(t *testing.T) {
	for _, rec := range fileRecords {
		key := `"` + rec.kind + `"`
		files := []struct{ name, content string }{
			{"plain", `{` + key + `:` + rec.fields + `}`},
			{"key in capitals", `{` + strings.ToUpper(key) + `:` + rec.fields + `}`},
			{"key repeated as null", `{` + key + `:` + rec.fields + `,` + key + `:null}`},
			{"key of the other record too", `{"` + rec.other + `":{},` + key + `:` + rec.fields + `}`},
			{"other fields beside the key", `{"title":"Ignored",` + key + `:` + rec.fields + `}`},
		}
		for _, write := range writes {
			for _, file := range files {
				t.Run(rec.kind+" "+write.args[0]+"/"+file.name, func(t *testing.T) {
					sent := make(chan string, 10)
					server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
						body, _ := io.ReadAll(r.Body)
						sent <- string(body)
						respond(http.StatusOK, `{"`+rec.kind+`":{"id":"x1","title":"New"}}`)(w, r)
					})
					args := append([]string{rec.kind}, write.args...)

					res := newCLI(t, server.URL).run(append(args, "--file", inputFile(t, file.content), "--title", "New")...)

					assert.Equal(t, 0, res.exitCode, "stderr: %s", res.stderr)
					require.Len(t, sent, 1)
					want := strings.Replace(rec.fields, `"Old"`, `"New"`, 1)
					if rec.kind+" "+write.args[0] == "routine create" {
						want = strings.Replace(want, `{`, `{"folder_id":null,`, 1) // always sent
					}
					assert.JSONEq(t, `{`+key+`:`+want+`}`, <-sent)
				})
			}
		}
	}
}
