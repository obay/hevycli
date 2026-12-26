package cmdutil

import "strings"

// CheckID returns an error when id cannot name a record, so that no request is
// sent for it. A blank ID, such as from an unset variable in a script, would
// turn the record's URL into the list's. "." and ".." stay as they are when
// escaped, so a server that normalises paths would read them as another path.
// kind names the record in the error, such as "workout".
func CheckID(kind, id string) error {
	switch strings.TrimSpace(id) {
	case "":
		return InvalidInputf("%s ID cannot be empty", kind)
	case ".", "..":
		return InvalidInputf("%s ID cannot be . or ..", kind)
	}
	return nil
}
