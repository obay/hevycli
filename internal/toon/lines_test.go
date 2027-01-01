package toon

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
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
		{"second row of a table", "l[2]{a,b}:\n  1,2\n  1,x: \"a\\nb\"", 3},
		{"after a comment", "# \\n\n\nnotes: a\\nb", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToJSON([]byte(tt.text))

			require.Error(t, err)
			assert.Contains(t, err.Error(), fmt.Sprintf("line %d: a \\ outside quotes", tt.line))
		})
	}
}

// unquotedBackslash returns the number of the first line with a backslash outside quotes.
func unquotedBackslash(data []byte) int {
	for line := range linesOf(data) {
		if slices.ContainsFunc(line.values, hasBareBackslash) {
			return line.number
		}
	}
	return 0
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
		value, err := lib.Decode([]byte(document))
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

// The library decides which text is in single quotes, as for a backslash. No text in
// double quotes here has single quotes around it.
func TestSingleQuotesAgreeWithTheLibrary(t *testing.T) {
	random := rand.New(rand.NewPCG(706, 1))
	pieces := []string{"'", "'", "'", "''", ",", "|", ":", ": ", " ", "- ", "{", "[", "a", "1", "é"}
	text := func() string {
		var b strings.Builder
		for range random.IntN(6) {
			b.WriteString(pieces[random.IntN(len(pieces))])
		}
		switch random.IntN(4) {
		case 0:
			return `"x` + b.String() + `"`
		case 1:
			return "'" + b.String() + "'"
		}
		return b.String()
	}
	quoted := func(value any) bool {
		text, ok := value.(string)
		return ok && len(text) > 1 && text[0] == '\'' && text[len(text)-1] == '\''
	}
	found, clean := 0, 0
	for range 50_000 {
		d := []string{",", "|"}[random.IntN(2)]
		mark := strings.TrimPrefix(d, ",")
		document := []string{
			"a: " + text() + "\nb: " + text(),
			"l[2]:\n  - " + text() + "\n  - a: " + text() + "\n    b: " + text(),
			"l[2" + mark + "]: " + text() + d + text() + "\nb: " + text(),
			"l[1" + mark + "]{a" + d + "b}:\n  " + text() + d + text() + "\nb: " + text(),
			"l[1]:\n  - r[1" + mark + "]{a" + d + "b}:\n      " + text() + d + text() + "\n    b: " + text(),
			"l[1:" + mark + "]{a" + d + "b}:\n  k: " + text() + d + text() + "\nb: " + text(),
		}[random.IntN(6)]
		value, err := lib.Decode([]byte(document))
		if err != nil {
			continue
		}
		want := anyValue(value, quoted)
		if want {
			found++
		} else {
			clean++
		}

		err = lostText([]byte(document))

		require.Equal(t, want, err != nil, "%s\nread as %#v, error: %v", document, value, err)
	}
	assert.Greater(t, found, 10_000)
	assert.Greater(t, clean, 5_000)
}

// anyValue reports whether is is true for a value anywhere in value.
func anyValue(value any, is func(any) bool) bool {
	switch value := value.(type) {
	case []any:
		return slices.ContainsFunc(value, func(item any) bool { return anyValue(item, is) })
	case map[string]any:
		for _, field := range value {
			if anyValue(field, is) {
				return true
			}
		}
		return false
	}
	return is(value)
}

// What FromJSON writes is read back as the same value and never refused, also with single
// quotes around a text. Everything else is as the library writes it.
func TestSingleQuotesSurviveTOON(t *testing.T) {
	random := rand.New(rand.NewPCG(706, 2))
	pieces := []string{"'", "'", "'", `"`, `\`, ",", ":", " ", "\n", "#", "- ", "[2]", "{", "a", "1", "é", "null"}
	text := func() string {
		var b strings.Builder
		for range random.IntN(6) {
			b.WriteString(pieces[random.IntN(len(pieces))])
		}
		if random.IntN(2) == 0 {
			return "'" + b.String() + "'"
		}
		return b.String()
	}
	quoted := 0
	for range 20_000 {
		value := map[string]any{
			"a": text(), "b": []any{text(), text()},
			"c": []any{map[string]any{"x": text(), "y": text()}, map[string]any{"x": text(), "y": 1.5}},
			"d": []any{map[string]any{"x": text(), "y": []any{map[string]any{"z": text()}}}, text()},
		}
		data, err := json.Marshal(value)
		require.NoError(t, err)

		written, err := FromJSON(data)

		require.NoError(t, err)
		got, err := ToJSON(written)
		require.NoError(t, err, "%s", written)
		require.JSONEq(t, string(data), string(got), "%s", written)
		plain, err := lib.Marshal(value)
		require.NoError(t, err)
		if lostText(plain) == nil {
			require.Equal(t, string(plain), string(written))
		} else {
			quoted++
		}
	}
	assert.Greater(t, quoted, 5_000)
}
