package cmdutil

import "strings"

// CheckID returns an error when id cannot name a record, so that no request is
// sent for it. A blank ID, such as from an unset variable in a script, would
// turn the record's URL into the list's. kind names the record in the error,
// such as "workout".
func CheckID(kind, id string) error {
	if strings.TrimSpace(id) == "" {
		return InvalidInputf("%s ID cannot be empty", kind)
	}
	return nil
}
