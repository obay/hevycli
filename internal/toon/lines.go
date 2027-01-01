package toon

import (
	"bytes"
	"fmt"
	"iter"
	"regexp"
	"strings"
)

// line is a line of a document that is not blank. A comment and the header of a table
// have no values.
type line struct {
	number  int
	comment bool // the line starts with #

	// text is the whole line. Its values stand from start to end, with delimiter between
	// them. A value is as it is written, with the spaces and quotes around it.
	text       string
	start, end int
	values     []string
	delimiter  byte
}

// linesOf yields the lines of data that are not blank.
//
// data is a document that the library has decoded, so it is well formed. Its lines are
// taken apart here as the library does it, because its result does not say what was
// quoted: a value is quoted only when it starts with a quote.
func linesOf(data []byte) iter.Seq[line] {
	return func(yield func(line) bool) {
		var open table // whose rows may follow
		for i, text := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
			trimmed := strings.TrimRight(strings.TrimSuffix(text, "\r"), " ")
			content := strings.TrimLeft(trimmed, " ")
			if content == "" {
				continue
			}
			next := line{number: i + 1, text: text, end: len(trimmed), delimiter: ','}
			indent := len(trimmed) - len(content)

			switch {
			case content[0] == '#':
				next.comment = true
			case open.delimiter != 0 && open.indent == indent:
				if open.keyed {
					content = content[indexUnquoted(content, ':')+1:]
				}
				next.values, next.delimiter = split(content, open.delimiter), open.delimiter
			default:
				next.values, next.delimiter, open = valuesOf(content, indent)
			}
			// The values are all that follows the names, up to the end of the line.
			next.start = next.end - len(strings.Join(next.values, ","))
			if !yield(next) {
				return
			}
		}
	}
}

// lostText returns an error for the first line of data that TOON reads in another way than
// its writer may have meant, which would lose or change text without a word:
//
//   - A comment after the first field. It can be the second line of a text, or stand for
//     what was left out. Before the first field it can be neither.
//   - A value in single quotes, which stay in the text. The library writes such a text
//     without double quotes; see quoteSingle.
//   - A backslash in a value outside quotes, which is taken as it is: notes: First\nSecond
//     would be saved with a backslash and an n in it. The library writes every text with a
//     backslash in quotes. A backslash in the name of a field is left to check.
func lostText(data []byte) error {
	started := false
	for line := range linesOf(data) {
		if line.comment {
			if started {
				return fmt.Errorf(`line %d: the line starts with #, so it is a comment and would not be sent; if it belongs to a text, put the whole text on one line in double quotes, such as "First\nSecond", otherwise remove the line`, line.number)
			}
			continue
		}
		for _, value := range line.values {
			if text, ok := inSingleQuotes(value); ok {
				return fmt.Errorf(`line %d: %s is in single quotes, which would stay in the text; write it as %s, or as "'100'" if the quotes belong to it, and a number without quotes`,
					line.number, strings.TrimSpace(value), doubleQuoted(text))
			}
			if hasBareBackslash(value) {
				return fmt.Errorf(`line %d: a \ outside quotes is not read as a line break or another character; put the whole text in double quotes, such as "First\nSecond", and write a \ that belongs to it as \\`, line.number)
			}
		}
		started = true
	}
	return nil
}

var quoteOrEscape = regexp.MustCompile(`\\.|"`)

// doubleQuoted returns text, which may already have escapes, in double quotes.
func doubleQuoted(text string) string {
	return `"` + quoteOrEscape.ReplaceAllStringFunc(text, func(part string) string {
		if part == `"` {
			return `\"`
		}
		return part
	}) + `"`
}

// hasBareBackslash reports whether value has a backslash and is not in quotes.
func hasBareBackslash(value string) bool {
	return strings.Contains(value, `\`) && !strings.HasPrefix(strings.TrimLeft(value, " "), `"`)
}

// inSingleQuotes returns the text between the single quotes around value, if it has them.
func inSingleQuotes(value string) (string, bool) {
	value = strings.Trim(value, " ")
	if len(value) < 2 || value[0] != '\'' || value[len(value)-1] != '\'' {
		return "", false
	}
	return value[1 : len(value)-1], true
}

// quoteSingle puts double quotes around the texts in single quotes in data, which the
// library has written. It is the same value in TOON, and lostText accepts it.
func quoteSingle(data []byte) []byte {
	if !bytes.Contains(data, []byte("'")) {
		return data
	}
	lines := strings.Split(string(data), "\n")
	for line := range linesOf(data) {
		for i, value := range line.values {
			if _, ok := inSingleQuotes(value); ok {
				text := strings.TrimLeft(value, " ")
				// Without escapes: the library itself quotes a text that needs one.
				line.values[i] = value[:len(value)-len(text)] + `"` + text + `"`
			}
		}
		lines[line.number-1] = line.text[:line.start] + strings.Join(line.values, string(line.delimiter)) + line.text[line.end:]
	}
	return []byte(strings.Join(lines, "\n"))
}

// table is a list or, when it is keyed, an object that has its fields in the header and
// a row on each line below. Nothing else can stand at the indentation of the rows: the
// library refuses it. The zero table has no rows.
type table struct {
	indent    int // of its rows
	delimiter byte
	keyed     bool
}

// valuesOf returns the values on a line that is not a row, what stands between them, and
// the table that the line opens.
func valuesOf(content string, indent int) ([]string, byte, table) {
	if item, ok := strings.CutPrefix(content, "- "); ok {
		content = strings.TrimLeft(item, " ")
		indent += 2 // where the fields of the item stand
	}
	colon := indexUnquoted(content, ':')
	if colon < 0 {
		return []string{content}, ',', table{} // an item without a name
	}
	bracket := indexUnquoted(content, '[')
	if bracket < 0 || bracket > colon {
		return []string{content[colon+1:]}, ',', table{} // a field
	}

	// The header of a list: name[2|]{a|b}: or name[2]: a,b
	size, rest, _ := strings.Cut(content[bracket+1:], "]")
	delimiter := byte(',')
	if last := size[len(size)-1]; last == '|' || last == '\t' {
		delimiter = last
	}
	if strings.HasPrefix(rest, "{") {
		return nil, delimiter, table{indent: indent + 2, delimiter: delimiter, keyed: strings.Contains(size, ":")}
	}
	return split(strings.TrimPrefix(rest, ":"), delimiter), delimiter, table{}
}

// split cuts text at each delimiter outside quotes.
func split(text string, delimiter byte) []string {
	var parts []string
	for {
		end := indexUnquoted(text, delimiter)
		if end < 0 {
			return append(parts, text)
		}
		parts = append(parts, text[:end])
		text = text[end+1:]
	}
}

// indexUnquoted returns the index of the first c in text outside quotes, or -1. Here
// every quote counts, also one inside an unquoted text, as in the library.
func indexUnquoted(text string, c byte) int {
	quoted := false
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '"':
			quoted = !quoted
		case quoted && text[i] == '\\':
			i++
		case !quoted && text[i] == c:
			return i
		}
	}
	return -1
}
