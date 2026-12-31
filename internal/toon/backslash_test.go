package toon

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	lib "github.com/toon-format/toon-go"
)

// Only a value, item or cell that starts with a double quote is quoted. A quote further
// inside is part of the text, whatever stands before it, and a backslash after it too.
func TestBackslashOutsideQuotesIsRefused(t *testing.T) {
	tests := []struct {
		name, text string
		line       int
	}{
		{"field, after a comma", `notes: Slow, "down\nup"`, 1},
		{"field, after a pipe", `notes: Slow | "a\nb"`, 1},
		{"field, after a tab", "notes: Slow\t\"a\\nb\"", 1},
		{"field, after a brace", `notes: Use {"a\nb"}`, 1},
		{"field, after a bracket", `notes: Use ["a\nb"]`, 1},
		{"field, after a colon", `notes: Say: "a\nb"`, 1},
		{"field, after a hyphen", `notes: - "a\nb"`, 1},
		{"field of an item", "l[1]:\n  - a: 1\n    notes: x, \"a\\nb\"", 3},
		{"first field of an item", "l[1]:\n  - notes: x, \"a\\nb\"", 2},
		{"item", "l[1]:\n  - x, \"a\\nb\"", 2},
		{"item in an item", "l[1]:\n  - - \"a\\nb\"", 2},
		{"inline list", `l[2]: 1,x "a\nb"`, 1},
		{"inline list with pipes", `l[2|]: 1|x, "a\nb"`, 1},
		{"cell after a pipe", "l[1]{a,b}:\n  1,x | \"a\\nb\"", 2},
		{"cell after a colon", "l[1]{a,b}:\n  1,:\"x\\ny\"", 2},
		{"first cell", "l[1]{a,b}:\n  - \"a\\nb\",1", 2},
		{"table with pipes", "l[1|]{a|b}:\n  1|x, \"a\\nb\"", 2},
		{"table with tabs", "l[1\t]{a\tb}:\n  1\tx, \"a\\nb\"", 2},
		{"table in an item", "l[1]:\n  - r[1|]{a|b}:\n      1|x, \"a\\nb\"", 3},
		{"keyed table", "l[1:]{a,b}:\n  k: 1,x | \"a\\nb\"", 2},
		{"field after a table", "l[1|]{a|b}:\n  1|2\nnotes: x| \"a\\nb\"", 3},
		{"after a comment in a table", "l[2]{a,b}:\n  1,2\n# \\n\n  1,x: \"a\\nb\"", 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToJSON([]byte(tt.text))

			require.Error(t, err)
			assert.Contains(t, err.Error(), fmt.Sprintf("line %d: a \\ outside quotes", tt.line))
		})
	}
}

// The library decides what is quoted. No quoted text here stands for a backslash, so one
// in a decoded value was outside quotes: the guard has to find those and no others.
func TestBackslashGuardAgreesWithTheLibrary(t *testing.T) {
	random := rand.New(rand.NewPCG(690, 3))
	pieces := []string{`\n`, `\"`, `\t`, `"`, `"`, `"`, ",", "|", "\t", ":", ": ", " ", "- ", "{", "}", "[", "]", "[2]", "#", "a", "1", "é"}
	text := func() string {
		var b strings.Builder
		for range random.IntN(7) {
			b.WriteString(pieces[random.IntN(len(pieces))])
		}
		if random.IntN(3) == 0 {
			return `"` + strings.ReplaceAll(strings.ReplaceAll(b.String(), `\"`, `'`), `"`, `\"`) + `"`
		}
		return b.String()
	}
	decoded, found := 0, 0
	for range 150_000 {
		d := []string{",", "|", "\t"}[random.IntN(3)]
		mark := strings.TrimPrefix(d, ",")
		document := []string{
			"a: " + text() + "\nb: " + text(),
			"o:\n  a: " + text() + "\nb: " + text(),
			"l[2]:\n  - " + text() + "\n  - " + text(),
			"l[2]:\n  - a: " + text() + "\n    b: " + text() + "\n  - " + text(),
			"l[2" + mark + "]: " + text() + d + text() + "\nb: " + text(),
			"l[1]:\n  - [2" + mark + "]: " + text() + d + text(),
			"l[2" + mark + "]{a" + d + "b}:\n  " + text() + d + text() + "\n  " + text() + d + text() + "\nb: " + text(),
			"l[1]:\n  - r[1" + mark + "]{a" + d + "b}:\n      " + text() + d + text() + "\n    b: " + text(),
			"l[2:" + mark + "]{a" + d + "b}:\n  k: " + text() + d + text() + "\n  m: " + text() + d + text() + "\nb: " + text(),
		}[random.IntN(9)]
		// Not strict, so that a wrong number of rows does not hide a line from the test.
		value, err := lib.Decode([]byte(document), lib.WithStrictMode(false))
		if err != nil {
			continue
		}
		inValue, inName := hasBackslash(value)
		if inName {
			continue // check refuses the name
		}
		decoded++
		if inValue {
			found++
		}
		require.Equal(t, inValue, unquotedBackslash([]byte(document)) > 0, "%s\nread as %#v", document, value)
	}
	assert.Greater(t, decoded, 50_000)
	assert.Greater(t, found, 20_000)
	assert.Greater(t, decoded-found, 20_000)
}

func hasBackslash(value any) (inValue, inName bool) {
	switch value := value.(type) {
	case string:
		return strings.Contains(value, `\`), false
	case []any:
		for _, item := range value {
			v, n := hasBackslash(item)
			inValue, inName = inValue || v, inName || n
		}
	case map[string]any:
		for name, field := range value {
			v, n := hasBackslash(field)
			inValue, inName = inValue || v, inName || n || strings.Contains(name, `\`)
		}
	}
	return inValue, inName
}

// What the library writes is never refused, with any delimiter.
func TestBackslashInQuotesIsAccepted(t *testing.T) {
	random := rand.New(rand.NewPCG(690, 4))
	for range 10_000 {
		object := map[string]any{"a": randomValue(random, 4), "b": randomValue(random, 4)}
		for _, delimiter := range []lib.Delimiter{lib.DelimiterComma, lib.DelimiterPipe, lib.DelimiterTab} {
			text, err := lib.Marshal(object, lib.WithDelimiter(delimiter))
			require.NoError(t, err)
			require.Zero(t, unquotedBackslash(text), "%s", text)
		}
	}
}
