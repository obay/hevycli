package toon

import "strings"

// unquotedBackslash returns the number of the first line of data with a backslash in a
// value outside quotes, or 0. TOON takes it as it is, so notes: First\nSecond would be
// saved with a backslash and an n in it. The library writes every text with a backslash
// in quotes. A backslash in the name of a field is left to check.
//
// data is a document that the library has decoded, so it is well formed. Its lines are
// taken apart here as the library does it, because its result does not say what was
// quoted: a value is quoted only when it starts with a quote.
func unquotedBackslash(data []byte) int {
	var open table // whose rows may follow
	for i, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		line = strings.TrimRight(strings.TrimSuffix(line, "\r"), " ")
		content := strings.TrimLeft(line, " ")
		if content == "" || content[0] == '#' {
			continue // blank, or a comment
		}
		indent := len(line) - len(content)

		var values []string
		if open.indent == indent && open.hasRow(content) {
			if open.keyed {
				content = content[indexUnquoted(content, ':')+1:]
			}
			values = split(content, open.delimiter)
		} else {
			values, open = valuesOf(content, indent)
		}
		for _, value := range values {
			if strings.Contains(value, `\`) && !strings.HasPrefix(strings.TrimLeft(value, " "), `"`) {
				return i + 1
			}
		}
	}
	return 0
}

// table is a list or, when it is keyed, an object that has its fields in the header and
// a row on each line below. The zero table has no rows.
type table struct {
	indent    int // of its rows
	delimiter byte
	keyed     bool
}

// hasRow reports whether content, at the indentation of the rows, is one of them. A field
// after the rows of a table in an item stands there too.
func (t table) hasRow(content string) bool {
	if t.delimiter == 0 {
		return false
	}
	colon := indexUnquoted(content, ':')
	delimiter := indexUnquoted(content, t.delimiter)
	return t.keyed || colon < 0 || delimiter >= 0 && delimiter < colon
}

// valuesOf returns the values on a line that is not a row, and the table that it opens.
func valuesOf(content string, indent int) ([]string, table) {
	if item, ok := strings.CutPrefix(content, "- "); ok {
		content = strings.TrimLeft(item, " ")
		indent += 2 // where the fields of the item stand
	}
	colon := indexUnquoted(content, ':')
	if colon < 0 {
		return []string{content}, table{} // an item without a name
	}
	bracket := indexUnquoted(content, '[')
	if bracket < 0 || bracket > colon {
		return []string{content[colon+1:]}, table{} // a field
	}

	// The header of a list: name[2|]{a|b}: or name[2]: a,b
	size, rest, _ := strings.Cut(content[bracket+1:], "]")
	delimiter := byte(',')
	if last := size[len(size)-1]; last == '|' || last == '\t' {
		delimiter = last
	}
	if strings.HasPrefix(rest, "{") {
		return nil, table{indent: indent + 2, delimiter: delimiter, keyed: strings.Contains(size, ":")}
	}
	return split(strings.TrimPrefix(rest, ":"), delimiter), table{}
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
