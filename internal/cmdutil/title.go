package cmdutil

import (
	"fmt"
	"strings"
)

// CleanTitle returns title without surrounding spaces, or an error when
// nothing is left. kind names the item in the error, such as "folder".
func CleanTitle(kind, title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", fmt.Errorf("%s title cannot be empty", kind)
	}
	return title, nil
}
