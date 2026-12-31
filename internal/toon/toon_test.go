package toon

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The values that a text format gets wrong come back as they were: same value, same type.
func TestValuesSurviveTOON(t *testing.T) {
	values := map[string]string{
		"number as text":             `"100"`,
		"decimal as text":            `"62.50"`,
		"negative number as text":    `"-5"`,
		"leading zero as text":       `"0123"`,
		"exponent as text":           `"1E5"`,
		"true as text":               `"true"`,
		"null as text":               `"null"`,
		"empty text":                 `""`,
		"digit-only ID":              `"12345678"`,
		"ID beyond 2^53 as text":     `"123456789012345678901234567890"`,
		"null":                       `null`,
		"true":                       `true`,
		"false":                      `false`,
		"zero":                       `0`,
		"decimal":                    `62.25`,
		"long decimal":               `62.123456789012344`,
		"small decimal":              `0.1`,
		"tiny decimal":               `1e-7`,
		"negative":                   `-2.5`,
		"largest whole number":       `9007199254740991`,
		"smallest whole number":      `-9007199254740991`,
		"empty list":                 `[]`,
		"empty object":               `{}`,
		"list of one empty object":   `[{}]`,
		"list with an empty list":    `[[],[1]]`,
		"list of text and null":      `["a",null,"1","true"]`,
		"table":                      `[{"a":1,"b":"1"},{"a":null,"b":""}]`,
		"nested table":               `[{"a":1,"r":{"start":8,"end":null}},{"a":2,"r":{"start":null,"end":12}}]`,
		"rows with other fields":     `[{"a":1},{"b":2}]`,
		"object of like objects":     `{"x":{"a":1},"y":{"a":2}}`,
		"several lines":              `"First\nSecond: slow\n\n# Third\r\n- Fourth\n"`,
		"backslash":                  `"a\\nb \\ c"`,
		"quotes":                     `"Say \"go\", then 5\" more"`,
		"starts with a quote":        `"\"Push\" day"`,
		"colon":                      `"Rest: 90"`,
		"comma":                      `"one, two"`,
		"brackets":                   `"[2]: {a}"`,
		"list marker":                `"- item"`,
		"comment marker":             `"# 1"`,
		"pipe and tab":               `"a|b\tc"`,
		"emoji":                      `"💪🏽 Beine 🦵"`,
		"other scripts":              `"صدر وكتف é 胸"`,
		"spaces around":              `"  Slow  "`,
		"only spaces":                `"   "`,
		"tab and line breaks around": `"\t\nSlow\n\t"`,
		"no-break space around":      `"\u00a0Slow\u00a0"`,
		"control characters":         `"\u0000\u0001\u001b[31m\u007f\u0085"`,
		"line separators":            `"a\u2028b\u2029c"`,
		"byte order mark":            `"\ufeffa"`,
		"end mark":                   `"end_of: routine"`,
	}
	for name, value := range values {
		places := map[string]string{
			"field":  `{"x":` + value + `}`,
			"nested": `{"r":{"before":1,"x":` + value + `,"after":"z"}}`,
			"table":  `{"l":[{"x":` + value + `,"y":1},{"x":` + value + `,"y":2}]}`,
			"list":   `{"l":[{"x":` + value + `,"y":1},{"z":[]}]}`,
			"items":  `{"l":[` + value + `,` + value + `]}`,
		}
		for place, document := range places {
			t.Run(name+"/"+place, func(t *testing.T) {
				text, err := FromJSON([]byte(document))
				require.NoError(t, err)
				back, err := ToJSON(text)
				require.NoError(t, err, "%s", text)

				assert.JSONEq(t, document, string(back), "%s", text)
			})
		}
	}
}

// Random documents, from a fixed seed, reach the combinations nobody thought of.
func TestRandomDocumentsSurviveTOON(t *testing.T) {
	random := rand.New(rand.NewPCG(690, 2))
	for range 20_000 {
		document, err := json.Marshal(map[string]any{"a": randomValue(random, 4), "b": randomValue(random, 4)})
		require.NoError(t, err)

		text, err := FromJSON(document)
		require.NoError(t, err, "%s", document)
		back, err := ToJSON(text)
		require.NoError(t, err, "%s", text)

		require.JSONEq(t, string(document), string(back), "%s", text)
	}
}

func randomValue(random *rand.Rand, depth int) any {
	pieces := []string{"a", "Z", " ", "  ", "\n", "\r", "\t", `"`, `\`, `\n`, ":", ": ", ",", "|", "-", "- ", "#", "[", "]", "[2]:",
		"{", "}", "0", "1", "42", ".", "e5", "true", "null", "é", "💪", "\u00a0", "\ufeff", "\x00", "\x1b", "end_of: routine"}
	kinds := 5
	if depth > 0 {
		kinds = 8
	}
	switch random.IntN(kinds) {
	case 0:
		return nil
	case 1:
		return random.IntN(2) == 0
	case 2:
		return random.Int64N(2*maxWhole+1) - maxWhole
	case 3:
		return random.NormFloat64() * 100
	case 4:
		var text strings.Builder
		for range random.IntN(6) {
			text.WriteString(pieces[random.IntN(len(pieces))])
		}
		return text.String()
	case 5: // rows with the same fields, which TOON writes as a table
		rows := make([]any, random.IntN(4))
		for i := range rows {
			rows[i] = map[string]any{"a": randomValue(random, 0), "b": map[string]any{"c": randomValue(random, 0)}}
		}
		return rows
	case 6:
		list := make([]any, random.IntN(4))
		for i := range list {
			list[i] = randomValue(random, depth-1)
		}
		return list
	default:
		object := map[string]any{}
		for _, name := range []string{"a", "b", "weight_kg", "D"} {
			if random.IntN(2) == 0 {
				object[name] = randomValue(random, depth-1)
			}
		}
		return object
	}
}

// The text is written out here by hand, not by the library, and keeps the order of the JSON.
func TestFromJSONKeepsOrder(t *testing.T) {
	const document = `{"title":"100","id":"x1","notes":"Slow\nThen fast","exercises":[` +
		`{"index":0,"exercise_template_id":"12345678","sets":[{"type":"warmup","weight_kg":60,"reps":10},{"type":"normal","weight_kg":102.5,"reps":8}]},` +
		`{"index":1,"exercise_template_id":"D04AC939","superset_id":null,"sets":[]}]}`

	text, err := FromJSON([]byte(document))

	require.NoError(t, err)
	assert.Equal(t, `title: "100"
id: x1
notes: "Slow\nThen fast"
exercises[2]:
  - index: 0
    exercise_template_id: "12345678"
    sets[2]{type,weight_kg,reps}:
      warmup,60,10
      normal,102.5,8
  - index: 1
    exercise_template_id: D04AC939
    superset_id: null
    sets: []`, string(text))
}

// The library holds a number as a float64 and changes a larger whole number without a word.
func TestLargeWholeNumbersAreRefused(t *testing.T) {
	for _, number := range []string{
		"9007199254740992", "9007199254740993", "-9007199254740992", "123456789012345678", "1e20", "9007199254740992.5",
	} {
		t.Run(number, func(t *testing.T) {
			_, err := FromJSON([]byte(`{"l":[{"a":1},{"folder_id":` + number + `}]}`))
			require.Error(t, err)
			assert.Contains(t, err.Error(), `"folder_id" in item 2 of "l"`)
			assert.Contains(t, err.Error(), "9007199254740991")

			_, err = ToJSON([]byte("l[2]{folder_id}:\n  1\n  " + number))
			require.Error(t, err)
			assert.Contains(t, err.Error(), `"folder_id" in item 2 of "l"`)
			assert.Contains(t, err.Error(), "9007199254740991")
			assert.Contains(t, err.Error(), "use JSON")
			assert.Contains(t, err.Error(), `put it in double quotes, such as "123"`)
		})
	}
	// It does not fit a float64 at all, and the library would write it as text.
	_, err := FromJSON([]byte(`{"weight_kg":1e400}`))
	assert.Error(t, err)
}

func TestFromJSONRefusesWhatIsNotJSON(t *testing.T) {
	for _, document := range []string{``, `{`, `{"a":1`, `{"a":1}}`, `{"a":1} {"b":2}`, `[1,]`, `{"a"}`, `title: Old`} {
		_, err := FromJSON([]byte(document))
		assert.Error(t, err, "%s", document)
	}
}

// What the library reads in a way that its writer did not mean is an error with its line
// or its field: a record would lose text or get text that nobody wrote.
func TestToJSONRefuses(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"row missing", "a: 1\nsets[2]{reps}:\n  8", "line 2: "},
		{"row too many", "sets[1]{reps}:\n  8\n  9", "line 1: "},
		{"cell missing", "sets[1]{type,reps}:\n  normal", "line 2: "},
		{"field twice", "title: A\ntitle: B", "line 2: "},
		{"field twice in other capitals", "title: A\nTitle: B", `"Title" and "title"`},
		{"text on a line of its own", "title: A\nmore", "line 2: "},
		{"odd indentation", "a:\n   b: 1", "line 2: "},
		{"no closing quote", "a: 1\ntitle: \"Push", "line 2: "},
		{"text after the closing quote", `title: "Push" day`, "line 1: "},
		{"not UTF-8", "a: 1\ntitle: \xff", "line 2: "},

		{"second line of a text", "notes: First\nSecond set: slow", `"Second set" is not the name of a field`},
		{"how to write several lines", "notes: First\nSecond set: slow", `in double quotes, such as "First\nSecond"`},
		{"how to write a line break", `notes: First\nSecond`, `in double quotes, such as "First\nSecond"`},
		{"line break outside quotes", "a: 1\n" + `notes: First\nSecond`, "line 2: "},
		{"line break after a quote inside", `notes: 5" plate\nSecond`, "line 1: "},
		{"line break in quotes inside", `notes: say "a\nb"`, "line 1: "},
		{"line break in a cell", "l[1]{a,b}:\n  1,First\\nSecond", "line 2: "},
		{"line break in an item", "l[2]:\n  - \"a\\nb\"\n  - a\\nb", "line 3: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToJSON([]byte(tt.text))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

// Files from other systems and hands are read as they are meant.
func TestToJSONReads(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"Windows line breaks", "title: Old\r\nsets[1]{type,reps}:\r\n  normal,8\r\n", `{"title":"Old","sets":[{"type":"normal","reps":8}]}`},
		{"byte order mark", "\ufefftitle: Old", `{"title":"Old"}`},
		{"comment", "# a \\n in a comment\ntitle: Old", `{"title":"Old"}`},
		{"quoted everywhere", `"title": "a\nb"`, `{"title":"a\nb"}`},
		{"quoted cells", "l[1]{\"a\",b}:\n  \"a\\nb\" , \"c\\\\d\"", `{"l":[{"a":"a\nb","b":"c\\d"}]}`},
		{"quoted items", `l[2]: "a\nb","\t"`, `{"l":["a\nb","\t"]}`},
		{"time without quotes", "start_time: 2026-12-01T09:00:00Z", `{"start_time":"2026-12-01T09:00:00Z"}`},
		{"spaces around are not text", "title:   Old  ", `{"title":"Old"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToJSON([]byte(tt.text))

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}

// The error for a wrong type names the field, where it is and how to write it, without
// names from the Go code.
func TestWrongType(t *testing.T) {
	type set struct {
		Type   string   `json:"type"`
		Weight *float64 `json:"weight_kg,omitempty"`
		Reps   *int     `json:"reps,omitempty"`
	}
	type record struct {
		Title   string `json:"title"`
		Private *bool  `json:"is_private"`
		Sets    []set  `json:"sets"`
		Range   *struct {
			Start *float64 `json:"start"`
		} `json:"rep_range"`
	}
	type request struct {
		Record record `json:"record"`
	}
	tests := []struct{ name, document, want string }{
		{"right", `{"record":{"title":"A","is_private":true,"sets":[{"type":"normal","weight_kg":2.5,"reps":8}],"unknown":5}}`, ``},
		{"null", `{"record":{"title":null,"is_private":null,"sets":null,"rep_range":null}}`, ``},
		{"number for text", `{"record":{"title":100}}`, `"title" in "record" is a number, but has to be text: put it in double quotes, such as "100"`},
		{"true for text", `{"record":{"title":true}}`, `"title" in "record" is true or false, but has to be text: put it in double quotes, such as "true"`},
		{"nothing for text", `{"record":{"title":{}}}`, `"title" in "record" has no value, but has to be text: write "" for an empty text`},
		{"list for text", `{"record":{"title":[]}}`, `"title" in "record" is a list, but has to be text`},
		{"in other capitals", `{"record":{"TITLE":100}}`, `"TITLE" in "record" is a number, but has to be text: put it in double quotes, such as "100"`},
		{"text for a number", `{"record":{"sets":[{"type":"normal"},{"weight_kg":"100"}]}}`,
			`"weight_kg" in item 2 of "sets" in "record" is text, but has to be a number: write it without quotes and unit`},
		{"empty cell for a number", `{"record":{"sets":[{"reps":""}]}}`,
			`"reps" in item 1 of "sets" in "record" is an empty text, but has to be a whole number: write null for no value`},
		{"decimal for a whole number", `{"record":{"sets":[{"reps":8.5}]}}`,
			`"reps" in item 1 of "sets" in "record" is a decimal, but has to be a whole number`},
		{"text for true or false", `{"record":{"is_private":"yes"}}`, `"is_private" in "record" is text, but has to be true or false, without quotes`},
		{"text for a list", `{"record":{"sets":"none"}}`, `"sets" in "record" is text, but has to be a list`},
		{"text for fields", `{"record":{"sets":["a"]}}`, `item 1 of "sets" in "record" is text, but has to hold fields`},
		{"number for fields", `{"record":{"rep_range":8}}`, `"rep_range" in "record" is a number, but has to hold fields`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, WrongType([]byte(tt.document), &request{}))
		})
	}
}
